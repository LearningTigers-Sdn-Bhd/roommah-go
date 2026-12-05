package myinvois

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"time"
)

const signatureID = "urn:oasis:names:specification:ubl:signature:Invoice"
const signatureMethod = "urn:oasis:names:specification:ubl:dsig:enveloped:xades"
const digestAlgorithm = "http://www.w3.org/2001/04/xmlenc#sha256"
const propertiesID = "id-xades-signed-props"

var ErrSigningCertificate = errors.New("Use a current X.509 PEM certificate and its matching RSA PEM private key.")

type Signer struct {
	cert *x509.Certificate
	key  *rsa.PrivateKey
}

func NewSigner(certificatePEM, privateKeyPEM string, at time.Time) (Signer, error) {
	certPEM, _ := pem.Decode([]byte(certificatePEM))
	keyPEM, _ := pem.Decode([]byte(privateKeyPEM))
	if certPEM == nil || certPEM.Type != "CERTIFICATE" || keyPEM == nil {
		return Signer{}, ErrSigningCertificate
	}
	cert, err := x509.ParseCertificate(certPEM.Bytes)
	if err != nil || at.Before(cert.NotBefore) || at.After(cert.NotAfter) {
		return Signer{}, ErrSigningCertificate
	}
	key, err := parsePrivateKey(keyPEM)
	if err != nil || key.Validate() != nil || key.N.BitLen() < 2048 || !key.PublicKey.Equal(cert.PublicKey) {
		return Signer{}, ErrSigningCertificate
	}
	return Signer{cert, key}, nil
}

func parsePrivateKey(block *pem.Block) (*rsa.PrivateKey, error) {
	switch block.Type {
	case "RSA PRIVATE KEY":
		return x509.ParsePKCS1PrivateKey(block.Bytes)
	case "PRIVATE KEY":
		parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if key, ok := parsed.(*rsa.PrivateKey); err == nil && ok {
			return key, nil
		}
	}
	return nil, ErrSigningCertificate
}

type ublNode map[string]any

type Invoice struct {
	DocumentNamespace  string           `json:"_D"`
	AggregateNamespace string           `json:"_A"`
	BasicNamespace     string           `json:"_B"`
	Invoices           []map[string]any `json:"Invoice"`
}

func NewInvoice(invoice map[string]any) Invoice {
	return Invoice{
		DocumentNamespace:  "urn:oasis:names:specification:ubl:schema:xsd:Invoice-2",
		AggregateNamespace: "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2",
		BasicNamespace:     "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2",
		Invoices:           []map[string]any{invoice},
	}
}

func (s Signer) Sign(d Invoice, at time.Time) ([]byte, error) {
	if len(d.Invoices) != 1 || d.Invoices[0] == nil {
		return nil, errors.New("sign an individual MyInvois document")
	}
	contents := make(map[string]any, len(d.Invoices[0])+2)
	for name, node := range d.Invoices[0] {
		if name != "UBLExtensions" && name != "Signature" {
			contents[name] = node
		}
	}
	d.Invoices = []map[string]any{contents}
	unsigned, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	digest := sha256.Sum256(unsigned)
	signature, err := rsa.SignPKCS1v15(nil, s.key, crypto.SHA256, digest[:])
	if err != nil {
		return nil, err
	}
	extension, err := s.extensions(at, base64.StdEncoding.EncodeToString(digest[:]), base64.StdEncoding.EncodeToString(signature))
	if err != nil {
		return nil, err
	}
	contents["UBLExtensions"] = extension
	contents["Signature"] = []ublNode{{"ID": value(signatureID), "SignatureMethod": value(signatureMethod)}}
	return json.Marshal(d)
}

func value(v any) []ublNode { return []ublNode{{"_": v}} }

func digestBase64(v []byte) string {
	digest := sha256.Sum256(v)
	return base64.StdEncoding.EncodeToString(digest[:])
}

func (s Signer) extensions(at time.Time, docDigest, signature string) ([]ublNode, error) {
	issuer := value(s.cert.Issuer.String())
	serial := value(s.cert.SerialNumber.String())
	qualifying := s.signedProperties(at, issuer, serial)
	properties, err := json.Marshal(qualifying)
	if err != nil {
		return nil, err
	}
	body := ublNode{
		"Id":     "signature",
		"Object": []ublNode{{"QualifyingProperties": []qualifyingProperties{qualifying}}},
		"KeyInfo": []ublNode{{"X509Data": []ublNode{{
			"X509Certificate":  value(base64.StdEncoding.EncodeToString(s.cert.Raw)),
			"X509SubjectName":  value(s.cert.Subject.String()),
			"X509IssuerSerial": []ublNode{{"X509IssuerName": issuer, "X509SerialNumber": serial}},
		}}}},
		"SignedInfo":     signedInfo(docDigest, digestBase64(properties)),
		"SignatureValue": value(signature),
	}
	info := []ublNode{{"ID": value("urn:oasis:names:specification:ubl:signature:1"),
		"ReferencedSignatureID": value(signatureID), "Signature": []ublNode{body}}}
	return []ublNode{{"UBLExtension": []ublNode{{
		"ExtensionURI": value(signatureMethod), "ExtensionContent": []ublNode{{
			"UBLDocumentSignatures": []ublNode{{"SignatureInformation": info}},
		}},
	}}}}, nil
}

type qualifyingProperties struct {
	Target           string             `json:"Target"`
	SignedProperties []signedProperties `json:"SignedProperties"`
}

type digestMethodNode struct {
	Empty     string `json:"_"`
	Algorithm string `json:"Algorithm"`
}

type signedProperties struct {
	ID                  string `json:"Id"`
	SignatureProperties []struct {
		SigningTime        []ublNode `json:"SigningTime"`
		SigningCertificate []ublNode `json:"SigningCertificate"`
	} `json:"SignedSignatureProperties"`
}

func (s Signer) signedProperties(at time.Time, issuer, serial []ublNode) qualifyingProperties {
	props := signedProperties{ID: propertiesID, SignatureProperties: []struct {
		SigningTime        []ublNode `json:"SigningTime"`
		SigningCertificate []ublNode `json:"SigningCertificate"`
	}{{
		SigningTime: value(at.UTC().Format(time.RFC3339)),
		SigningCertificate: []ublNode{{"Cert": []ublNode{{
			"CertDigest": []ublNode{{"DigestMethod": []digestMethodNode{{Algorithm: digestAlgorithm}},
				"DigestValue": value(digestBase64(s.cert.Raw))}},
			"IssuerSerial": []ublNode{{"X509IssuerName": issuer, "X509SerialNumber": serial}},
		}}}},
	}}}
	return qualifyingProperties{Target: "signature", SignedProperties: []signedProperties{props}}
}

func signedInfo(docDigest, propsDigest string) []ublNode {
	method := []ublNode{{"_": "", "Algorithm": digestAlgorithm}}
	return []ublNode{{
		"SignatureMethod": []ublNode{{"_": "", "Algorithm": "http://www.w3.org/2001/04/xmldsig-more#rsa-sha256"}},
		"Reference": []ublNode{
			{"Type": "http://uri.etsi.org/01903/v1.3.2#SignedProperties", "URI": "#" + propertiesID,
				"DigestMethod": method, "DigestValue": value(propsDigest)},
			{"Type": "", "URI": "", "DigestMethod": method, "DigestValue": value(docDigest)},
		},
	}}
}
