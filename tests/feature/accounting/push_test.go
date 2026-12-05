package accounting_test

import (
	"encoding/json"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/numeric"

	"app/actions/accounting"
	"app/jobs"
	"app/models"
)

func TestClosedDatePushesBalancedDraftOnce(t *testing.T) {
	f := journalSetup(t, true, true)
	f.allowAccounts()
	f.http.Respond(stagingURL+"/journal_entries", accepted())
	job := jobs.PushDailyJournal{PropertyID: f.p.ID, BusinessDateID: f.day.ID}
	f.client.Attempt(job).AssertSucceeded()
	f.client.Attempt(job).AssertSucceeded()
	row := f.sync(t)
	if row.Status != models.AccountingPushed || row.ExternalID == nil || *row.ExternalID != "1211" || row.Attempts != 1 {
		t.Fatalf("unexpected journal sync: %+v", row)
	}
	f.http.AssertSentCount(2)
	verifyDraft(t, f)
}

func verifyDraft(t *testing.T, f journalFixture) {
	t.Helper()
	req := f.http.Sent()[1]
	if req.Method != "POST" || !req.HasHeader("Authorization", "Bearer property-token") || !req.HasHeader("Company-Subdomain", "seaview") {
		t.Fatal("expected authenticated staging push")
	}
	var input struct {
		Date         string `json:"date"`
		Currency     string `json:"currency_code"`
		Reference    string `json:"number2"`
		ExchangeRate int    `json:"exchange_rate"`
		Status       string `json:"status"`
		Lines        []struct {
			Line    int          `json:"line"`
			Account int          `json:"account_id"`
			Debit   *json.Number `json:"debit_amount"`
			Credit  *json.Number `json:"credit_amount"`
		} `json:"journal_items"`
	}
	if err := json.Unmarshal(req.Body, &input); err != nil {
		t.Fatal(err)
	}
	if input.Date != f.day.Date.String() || input.Currency != "MYR" || input.Reference != accounting.Reference(&f.p, f.day.Date) ||
		input.Status != "draft" || input.ExchangeRate != 1 || len(input.Lines) != 4 {
		t.Fatalf("unexpected draft: %s", req.Body)
	}
	credit := map[int]string{11: "100.00", 12: "6.00"}
	debit := map[int]string{13: "50.00", 14: "56.00"}
	for i, line := range input.Lines {
		if line.Line != i+1 || !checkAmount(line.Debit, debit[line.Account]) || !checkAmount(line.Credit, credit[line.Account]) {
			t.Fatalf("invalid line %d: %+v", i+1, line)
		}
	}
}

func checkAmount(v *json.Number, expected string) bool {
	if expected == "" {
		return v == nil
	}
	return v != nil && numeric.MustParse(v.String()).Equal(numeric.MustParse(expected))
}

func TestLostPushResponseLooksUpReferenceAndDoesNotRepost(t *testing.T) {
	f := journalSetup(t, true, true)
	f.allowAccounts()
	f.http.Respond(stagingURL+"/journal_entries", httpclienttest.Status(503))
	ref := accounting.Reference(&f.p, f.day.Date)
	f.http.Respond(stagingURL+"/journal_entries?*", httpclienttest.JSON(map[string]any{
		"transactions": []any{map[string]any{"id": 1211, "date": f.day.Date.String(), "number2": ref}},
	}))
	job := jobs.PushDailyJournal{PropertyID: f.p.ID, BusinessDateID: f.day.ID}
	if err := job.Handle(f.client.Context()); err == nil {
		t.Fatal("expected a retry after the ambiguous provider response")
	}
	f.client.Attempt(job).AssertSucceeded()
	f.client.Attempt(job).AssertSucceeded()
	if sync := f.sync(t); sync.Status != models.AccountingPushed || sync.Attempts != 2 {
		t.Fatalf("unexpected reconciled sync: %+v", sync)
	}
	f.http.AssertSentCount(3)
}

func TestKnownRefusalCanBeRetried(t *testing.T) {
	f := journalSetup(t, true, true)
	f.allowAccounts()
	f.http.Respond(stagingURL+"/journal_entries", httpclienttest.NewSequence(httpclienttest.Status(400), accepted()))
	job := jobs.PushDailyJournal{PropertyID: f.p.ID, BusinessDateID: f.day.ID}
	if err := job.Handle(f.client.Context()); err == nil {
		t.Fatal("expected a retry after a rejected request")
	}
	if row := f.sync(t); row.Status != models.AccountingFailed || row.SentAt != nil {
		t.Fatalf("definitive refusal is safe to retry, got %+v", row)
	}
	f.client.Attempt(job).AssertSucceeded()
	if row := f.sync(t); row.Status != models.AccountingPushed || row.Attempts != 2 {
		t.Fatalf("unexpected sync after retry: %+v", row)
	}
	f.http.AssertSentCount(4)
}

func TestUnmappedCodeFailsBeforeCallingBukku(t *testing.T) {
	f := journalSetup(t, false, true)
	err := accounting.PushDailyJournal(f.client.Context(), f.p.ID, f.day.ID)
	if err == nil || !strings.Contains(err.Error(), "UNIT") || !strings.Contains(err.Error(), "CASH") {
		t.Fatalf("expected the missing codes, got %v", err)
	}
	f.http.AssertNothingSent()
	if sync := f.sync(t); sync.Status != models.AccountingFailed || sync.SentAt != nil {
		t.Fatalf("unexpected sync for unmapped date: %+v", sync)
	}
}

func accepted() httpclienttest.Response {
	return httpclienttest.JSON(map[string]any{"transaction": map[string]int{"id": 1211}})
}
