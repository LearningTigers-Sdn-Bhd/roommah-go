package apiaccess_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions/access/apitokens"
	"app/commands"
	"app/database/factories"
	"app/models"
)

const initialWrite = `{"name":"Aisyah"}`

func TestAPIWriteReplaysOriginalResponseAndConflictsOnChangedInput(t *testing.T) {
	client, property, token, path := newWriteClient(t)
	request := client.WithToken(token).WithHeader("Idempotency-Key", "one")
	first := request.PostBody(path, "application/json", []byte(initialWrite)).AssertCreated().
		AssertJSONPath("body", initialWrite).AssertHeaderMissing("Idempotent-Replayed")
	replay := request.PostBody(path, "application/json", []byte(initialWrite)).AssertCreated().
		AssertHeader("Idempotent-Replayed", "true").AssertHeader("Content-Type", "application/json")
	if replay.Body != first.Body {
		t.Fatalf("replay returned %q, want %q", replay.Body, first.Body)
	}
	request.PostBody(path, "application/json", []byte(`{"name":"Siti"}`)).AssertConflict().
		AssertJSONPath("error.code", "idempotency_conflict")
	request.PostBody(path+"?mode=other", "application/json", []byte(initialWrite)).AssertConflict()
	request.PostBody(path, "application/json; charset=utf-8", []byte(initialWrite)).AssertConflict()
	assertWriteCount(t, client.Context(), property.ID, 1)
	client.AssertDatabaseHas("api_idempotency_keys", db.Values{"property_id": property.ID, "idempotency_key": "one", "status": 201})
}

func TestAPIWriteKeysAreOptionalAndScopedToTokenAndRoute(t *testing.T) {
	client, property, token, path := newWriteClient(t)
	api := client.WithToken(token)
	api.PostJSON(path, nil).AssertCreated()
	api.PostJSON(path, nil).AssertCreated()
	client.AssertDatabaseEmpty("api_idempotency_keys")

	keyed := api.WithHeader("Idempotency-Key", "independent")
	keyed.PostJSON(path, nil).AssertCreated()
	keyed.PutJSON(path, nil).AssertCreated().AssertHeaderMissing("Idempotent-Replayed")
	keyed.PostJSON(path+"-other", nil).AssertCreated().AssertHeaderMissing("Idempotent-Replayed")
	second := issueToken(t, client.Context(), property.ID, models.APIAbilityAIChat)
	client.WithToken(second).WithHeader("Idempotency-Key", "independent").PostJSON(path, nil).
		AssertCreated().AssertHeaderMissing("Idempotent-Replayed")
	keyed.WithHeader("Idempotency-Key", "different-key").PostJSON(path, nil).AssertCreated().AssertHeaderMissing("Idempotent-Replayed")
	assertWriteCount(t, client.Context(), property.ID, 7)
	client.AssertDatabaseCount("api_idempotency_keys", 5)

	row, err := model.Query[models.APIToken]().WhereEq("property_id", property.ID).Oldest("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := apitokens.Revoke(client.Context(), property.ID, nil, row.ID); err != nil {
		t.Fatal(err)
	}
	keyed.PostJSON(path, nil).AssertUnauthorized().AssertHeaderMissing("Idempotent-Replayed")
}

func TestAPIWriteRejectsInvalidKeysAndMultipartBeforeWriting(t *testing.T) {
	client, property, token, path := newWriteClient(t)
	api := client.WithToken(token)
	for _, key := range []string{"", "two words", strings.Repeat("k", 101)} {
		api.WithHeader("Idempotency-Key", key).PostJSON(path, nil).
			AssertBadRequest().AssertJSONPath("error.code", "invalid_idempotency_key")
	}
	request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(initialWrite))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Add("Idempotency-Key", "first")
	request.Header.Add("Idempotency-Key", "second")
	api.Do(request).AssertBadRequest().AssertJSONPath("error.code", "invalid_idempotency_key")
	boundary := "probe-boundary"
	multipart := "--" + boundary + "\r\nContent-Disposition: form-data; name=\"name\"\r\n\r\nAisyah\r\n--" + boundary + "--\r\n"
	api.WithHeader("Idempotency-Key", "multipart").PostBody(path, "multipart/form-data; boundary="+boundary, []byte(multipart)).
		AssertUnsupportedMediaType()
	assertWriteCount(t, client.Context(), property.ID, 0)
	client.AssertDatabaseEmpty("api_idempotency_keys")
}

func TestAPIWriteReplaysRefusalsAndNoContentAndRollsBackFailures(t *testing.T) {
	client, property, token, path := newWriteClient(t)
	base := strings.TrimSuffix(path, "/create")
	api := client.WithToken(token).WithHeader("Idempotency-Key", "one")
	api.PostJSON(base+"/refuse", nil).AssertUnprocessable().AssertHeaderMissing("Idempotent-Replayed")
	api.PostJSON(base+"/refuse", nil).AssertUnprocessable().AssertHeader("Idempotent-Replayed", "true")
	api.PostJSON(base+"/fail", nil).AssertStatus(500)
	api.PostJSON(base+"/fail", nil).AssertStatus(500).AssertHeaderMissing("Idempotent-Replayed")
	api.PostJSON(base+"/unsupported", nil).AssertStatus(500)
	assertWriteCount(t, client.Context(), property.ID, 0)
	api.PostJSON(base+"/no-content", nil).AssertNoContent()
	api.PostJSON(base+"/no-content", nil).AssertNoContent().AssertHeader("Idempotent-Replayed", "true")
	assertWriteCount(t, client.Context(), property.ID, 1)
	client.AssertDatabaseCount("api_idempotency_keys", 2)
}

func TestAPIWriteReusesExpiredKeyAndPrunesOnlyExpiredResponses(t *testing.T) {
	client, property, token, path := newWriteClient(t)
	client.TravelTo(time.Date(2026, 12, 9, 2, 0, 0, 0, time.UTC))
	api := client.WithToken(token)
	reused := api.WithHeader("Idempotency-Key", "reused")
	api.WithHeader("Idempotency-Key", "expired").PostJSON(path, nil).AssertCreated()
	reused.PostJSON(path, nil).AssertCreated()
	client.Travel(24 * time.Hour)
	reused.PostBody(path, "application/json", []byte(initialWrite)).AssertCreated().AssertHeaderMissing("Idempotent-Replayed")
	if err := (&commands.PruneAPIIdempotency{}).Run(client.Context(), nil); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("api_idempotency_keys", 1)
	client.AssertDatabaseHas("api_idempotency_keys", db.Values{"property_id": property.ID, "idempotency_key": "reused"})
	reused.PostBody(path, "application/json", []byte(initialWrite)).AssertCreated().AssertHeader("Idempotent-Replayed", "true")
	assertWriteCount(t, client.Context(), property.ID, 3)
}

func newWriteClient(t *testing.T) (*laraveltest.Client, models.Property, string, string) {
	t.Helper()
	client := newAPIClient(t)
	property := client.Create(factories.Property)
	token := issueToken(t, client.Context(), property.ID, models.APIAbilityAIChat)
	return client, property, token, "/api/token-probe/" + property.Code + "/write/create"
}

func assertWriteCount(t *testing.T, ctx context.Context, propertyID int64, want int) {
	t.Helper()
	count, err := db.SelectOne[int](ctx, "select count(*) from activity_logs where property_id = ? and event = 'api_probe.written'", propertyID)
	if err != nil || count != want {
		t.Fatalf("expected %d committed API probe writes, got %d (%v)", want, count, err)
	}
}
