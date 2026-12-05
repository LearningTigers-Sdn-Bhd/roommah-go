package einvoice_test

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/numeric"
	"go.laravel.com/queuetest"

	"app/actions/einvoice"
	"app/actions/ledger"
	"app/integrations/myinvois"
	"app/jobs"
	"app/mails"
	"app/models"
)

func TestFolioSubmitSignsExactAmountsAndRefreshesOnce(t *testing.T) {
	f := invoiceSetup(t)
	taxLine(t, f, "SST", models.TaxRatePercent, "8.00", "28.00")
	taxLine(t, f, "TTX", models.TaxRateFlat, "10.00", "10.00")
	queued := queuetest.New(f.Client)
	base := "/p/" + f.Property.Code
	action := fmt.Sprintf("%s/stays/%d/folio/e-invoices", base, f.Stay.ID)
	submit := url.Values{"idempotency_key": {"request-1"}}
	first := f.Client.ActingAs(&f.Owner).Post(action, submit)
	row, err := einvoice.ByFolio(f.Client.Context(), f.Property.ID, f.Folio.ID)
	if err != nil {
		t.Fatal(err)
	}
	destination := fmt.Sprintf("%s/finance/e-invoices/%d", base, row.ID)
	first.AssertRedirect(destination)
	f.Client.ActingAs(&f.Owner).Post(action, submit).AssertRedirect(destination)
	queued.AssertPushed(func(job queuetest.Job[jobs.ProcessEInvoice]) bool { return job.Job.ID == row.ID })
	if !row.Total.Equal(numeric.FromInt(388)) {
		t.Fatalf("reported %s, want RM388", row.Total)
	}
	registerAccepted(f, row)
	f.HTTP.Respond(sandbox+"/api/v1.0/documentsubmissions/SUB123", statusResponse("Valid", true))
	job := jobs.ProcessEInvoice{PropertyID: f.Property.ID, ID: row.ID}
	if err := job.Handle(f.Client.Context()); !errors.Is(err, einvoice.ErrOperationPending) {
		t.Fatalf("submit: %v", err)
	}
	f.Client.Attempt(job).AssertSucceeded()
	f.Client.Attempt(job).AssertSucceeded()
	f.HTTP.AssertSentCount(3)
	verifySignedSubmission(t, f, row)
	validateGuestEmail(t, f, row)
}

func TestCreditAndCancellationUseImmutableProviderState(t *testing.T) {
	f := invoiceSetup(t)
	taxLine(t, f, "SST", models.TaxRatePercent, "8.00", "28.00")
	taxLine(t, f, "TTX", models.TaxRateFlat, "10.00", "10.00")
	row := validInvoice(t, f)
	credit, err := einvoice.PrepareCredit(f.Client.Context(), &f.Property, &f.Owner, row.ID, numeric.FromInt(108), false, "credit-1")
	if err != nil || !credit.Total.Equal(numeric.FromInt(108)) {
		t.Fatalf("credit = %s, %v", credit.Total, err)
	}
	_, err = einvoice.PrepareCredit(f.Client.Context(), &f.Property, &f.Owner, row.ID, numeric.FromInt(271), false, "credit-2")
	if !errors.Is(err, einvoice.ErrNothingToCredit) {
		t.Fatalf("expected rejection of credit that takes tourism tax, got %v", err)
	}
	if err := einvoice.ReserveCancellation(f.Client.Context(), &f.Property, &f.Owner, row.ID, "Incorrect details"); !errors.Is(err, einvoice.ErrNothingToCancel) {
		t.Fatalf("cancel with active credit: %v", err)
	}
	if _, err := ledger.ReopenFolio(f.Client.Context(), &f.Property, &f.Owner, f.Stay.ID); !errors.Is(err, ledger.ErrFolioHasEInvoice) {
		t.Fatalf("expected held folio, got %v", err)
	}
}

func TestCancellationJobSendsOnce(t *testing.T) {
	f := invoiceSetup(t)
	row := validInvoice(t, f)
	for range 2 {
		if err := einvoice.ReserveCancellation(f.Client.Context(), &f.Property, &f.Owner, row.ID, "Incorrect buyer details"); err != nil {
			t.Fatal(err)
		}
	}
	f.HTTP.Respond(sandbox+"/api/v1.0/documents/DOC456/details", statusResponse("Valid", false))
	f.HTTP.Respond(sandbox+"/api/v1.0/documents/state/DOC456/state", httpclienttest.JSON(map[string]string{"status": "Cancelled", "uuid": "DOC456"}))
	job := jobs.CancelEInvoice{PropertyID: f.Property.ID, ID: row.ID}
	f.Client.Attempt(job).AssertSucceeded()
	f.Client.Attempt(job).AssertSucceeded()
	f.HTTP.AssertSentCount(5)
	updated, err := einvoice.Find(f.Client.Context(), f.Property.ID, row.ID)
	if err != nil || updated.Status != models.EInvoiceCancelled {
		t.Fatalf("cancellation = %s, %v", updated.Status, err)
	}
}

func statusResponse(status string, batch bool) httpclienttest.Response {
	document := map[string]any{"status": status, "uuid": "DOC456", "longId": "LINK789", "dateTimeValidated": today}
	if batch {
		return httpclienttest.JSON(map[string]any{"documentSummary": []any{document}})
	}
	return httpclienttest.JSON(document)
}

func registerAccepted(f invoiceFixture, row models.EInvoiceSubmission) {
	f.HTTP.Respond(sandbox+"/api/v1.0/documentsubmissions", httpclienttest.JSON(map[string]any{
		"submissionUid": "SUB123", "acceptedDocuments": []any{map[string]string{"uuid": "DOC456", "invoiceCodeNumber": row.Number}},
	}).WithStatus(202))
}

func validInvoice(t *testing.T, f invoiceFixture) models.EInvoiceSubmission {
	t.Helper()
	row, err := einvoice.PrepareFolio(f.Client.Context(), &f.Property, &f.Owner, f.Stay.ID, "request-1")
	if err != nil {
		t.Fatal(err)
	}
	registerAccepted(f, row)
	f.HTTP.Respond(sandbox+"/api/v1.0/documentsubmissions/SUB123", statusResponse("Valid", true))
	job := jobs.ProcessEInvoice{PropertyID: f.Property.ID, ID: row.ID}
	if err := job.Handle(f.Client.Context()); !errors.Is(err, einvoice.ErrOperationPending) {
		t.Fatalf("submit: %v", err)
	}
	f.Client.Attempt(job).AssertSucceeded()
	return row
}

func validateGuestEmail(t *testing.T, f invoiceFixture, row models.EInvoiceSubmission) {
	t.Helper()
	emails := mailtest.New(f.Client)
	if err := einvoice.Email(f.Client.Context(), &f.Property, &f.Owner, row.ID); err != nil {
		t.Fatal(err)
	}
	emails.AssertQueued(func(msg mails.ValidatedEInvoice, queued mail.QueuedEmail) bool {
		return queued.HasTo("buyer@example.test") && msg.ActionURL == "https://preprod.myinvois.hasil.gov.my/DOC456/share/LINK789"
	})
}

func verifySignedSubmission(t *testing.T, f invoiceFixture, row models.EInvoiceSubmission) {
	t.Helper()
	sent := f.HTTP.Sent()
	req := sent[1]
	if !req.HasHeader("Authorization", "Bearer test-token") {
		t.Fatal("missing MyInvois bearer token")
	}
	var request struct {
		Documents []map[string]string `json:"documents"`
	}
	if err := json.Unmarshal(req.Body, &request); err != nil {
		t.Fatal(err)
	}
	posted := request.Documents[0]
	body, err := base64.StdEncoding.DecodeString(posted["document"])
	if err != nil {
		t.Fatal(err)
	}
	checksum := sha256.Sum256(body)
	if posted["codeNumber"] != row.Number || posted["documentHash"] != hex.EncodeToString(checksum[:]) ||
		!strings.Contains(string(body), `"Percent":[{"_":8.00}]`) {
		t.Fatalf("unexpected e-invoice request: %s", body)
	}
	verifySignature(t, f.Certificate, body)
}

func verifySignature(t *testing.T, pub *rsa.PublicKey, document []byte) {
	t.Helper()
	var invoice myinvois.Invoice
	decoder := json.NewDecoder(strings.NewReader(string(document)))
	decoder.UseNumber()
	if err := decoder.Decode(&invoice); err != nil {
		t.Fatal(err)
	}
	content := invoice.Invoices[0]
	signature := content["UBLExtensions"].([]any)[0].(map[string]any)["UBLExtension"].([]any)[0].(map[string]any)
	extension := signature["ExtensionContent"].([]any)[0].(map[string]any)["UBLDocumentSignatures"].([]any)[0].(map[string]any)
	info := extension["SignatureInformation"].([]any)[0].(map[string]any)["Signature"].([]any)[0].(map[string]any)
	value, err := base64.StdEncoding.DecodeString(info["SignatureValue"].([]any)[0].(map[string]any)["_"].(string))
	if err != nil {
		t.Fatal(err)
	}
	delete(content, "UBLExtensions")
	delete(content, "Signature")
	unsigned, err := json.Marshal(invoice)
	if err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(unsigned)
	if err := rsa.VerifyPKCS1v15(pub, crypto.SHA256, hash[:], value); err != nil {
		t.Fatal(err)
	}
}
