package fixtures

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"
)

func PostSignedCurlec(client *laraveltest.Client, secret, eventID, payload string) *webtest.Response {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return client.WithHeader("X-Razorpay-Signature", hex.EncodeToString(mac.Sum(nil))).
		WithHeader("X-Razorpay-Event-Id", eventID).
		PostJSON("/api/webhooks/curlec/test", json.RawMessage(payload))
}
