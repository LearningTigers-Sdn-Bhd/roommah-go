package myinvois

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/httpclient"
)

type HTTPGateway struct {
	live    string
	sandbox string
	mutex   sync.Mutex
	tokens  map[[32]byte]tokenResponse
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	expiresAt   time.Time
}

func NewHTTPGateway(live, sandbox string) *HTTPGateway {
	return &HTTPGateway{live: httpsBase(live), sandbox: httpsBase(sandbox), tokens: make(map[[32]byte]tokenResponse)}
}

func httpsBase(base string) string {
	u, err := url.Parse(strings.TrimSpace(base))
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return ""
	}
	return strings.TrimRight(u.String(), "/")
}

func (g *HTTPGateway) base(sandbox bool) string {
	if sandbox {
		return g.sandbox
	}
	return g.live
}

func (g *HTTPGateway) Available(sandbox bool) bool { return g.base(sandbox) != "" }

func (g *HTTPGateway) Login(ctx context.Context, c Credentials) (string, error) {
	key := sha256.Sum256([]byte(g.base(c.Sandbox) + "\x00" + c.ClientID + "\x00" + c.Secret))
	now := date.Now(ctx)
	g.mutex.Lock()
	cached := g.tokens[key]
	g.mutex.Unlock()
	if now.Before(cached.expiresAt) {
		return cached.AccessToken, nil
	}
	response, err := httpclient.Timeout(15*time.Second).CheckRedirect(refuseRedirect).AcceptJSON().Form(url.Values{
		"client_id": {c.ClientID}, "client_secret": {c.Secret}, "grant_type": {"client_credentials"},
	}).Post(ctx, g.base(c.Sandbox)+"/connect/token")
	if err := check("login", response, err); err != nil {
		return "", err
	}
	token, err := response.JSON[tokenResponse]()
	if err != nil || token.AccessToken == "" {
		return "", &APIError{Operation: "login"}
	}
	if token.ExpiresIn > 60 {
		token.expiresAt = now.Add(time.Duration(token.ExpiresIn-60) * time.Second)
		g.mutex.Lock()
		for k, v := range g.tokens {
			if !now.Before(v.expiresAt) {
				delete(g.tokens, k)
			}
		}
		g.tokens[key] = token
		g.mutex.Unlock()
	}
	return token.AccessToken, nil
}

func check(operation string, r *httpclient.Response, err error) error {
	if err != nil || r == nil {
		return &APIError{Operation: operation}
	}
	if !r.Successful() {
		return &APIError{Operation: operation, Status: r.Status}
	}
	return nil
}

type submittedDocument struct {
	Format string `json:"format"`
	Hash   string `json:"documentHash"`
	Number string `json:"codeNumber"`
	Body   string `json:"document"`
}

type submitResponse struct {
	UID      string `json:"submissionUid,case:ignore"`
	Accepted []struct {
		UUID   string `json:"uuid"`
		Number string `json:"invoiceCodeNumber"`
	} `json:"acceptedDocuments"`
	Rejected []struct {
		Number string `json:"invoiceCodeNumber"`
		Error  struct {
			Code string `json:"code"`
		} `json:"error"`
	} `json:"rejectedDocuments"`
}

func (g *HTTPGateway) Submit(ctx context.Context, c Credentials, token, number string, document []byte) (Submission, error) {
	hash := sha256.Sum256(document)
	input := submittedDocument{"JSON", hex.EncodeToString(hash[:]), number, base64.StdEncoding.EncodeToString(document)}
	res, err := request(token).JSON(map[string][]submittedDocument{"documents": {input}}).
		Post(ctx, g.base(c.Sandbox)+"/api/v1.0/documentsubmissions")
	if err := check("submission", res, err); err != nil {
		return Submission{}, err
	}
	output, err := res.JSON[submitResponse]()
	if err == nil {
		for _, item := range output.Accepted {
			if item.Number == number && item.UUID != "" && output.UID != "" {
				return Submission{UID: output.UID, UUID: item.UUID}, nil
			}
		}
		for _, item := range output.Rejected {
			if item.Number == number {
				return Submission{Rejected: true, Code: SafeRejectionCode(item.Error.Code)}, nil
			}
		}
	}
	return Submission{}, &APIError{Operation: "submission"}
}

func request(token string) *httpclient.Client {
	return httpclient.Timeout(20 * time.Second).CheckRedirect(refuseRedirect).AcceptJSON().Token(token)
}

func refuseRedirect(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
