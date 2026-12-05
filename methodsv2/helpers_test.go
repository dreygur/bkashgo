package methodsv2_test

import (
	"testing"

	"github.com/dreygur/bkashgo/v2/internal/mockgateway"
	"github.com/dreygur/bkashgo/v2/methodsv2"
	"github.com/dreygur/bkashgo/v2/models"
)

const (
	testUsername  = "mock-user"
	testPassword  = "mock-pass"
	testAppKey    = "mock-app-key"
	testAppSecret = "mock-app-secret"
	testIdToken   = "mock-id-token"

	sandboxHost = "tokenized.sandbox.bka.sh"
	liveHost    = "tokenized.pay.bka.sh"
	gatewayPath = "/v2/tokenized-checkout"
)

func newBkash() *methodsv2.Bkash {
	return &methodsv2.Bkash{
		Username:  testUsername,
		Password:  testPassword,
		AppKey:    testAppKey,
		AppSecret: testAppSecret,
	}
}

func mockToken() *models.TokenResponse {
	return &models.TokenResponse{IdToken: testIdToken}
}

// assertCall checks one authorized call to uri with exactly body.
func assertCall(t *testing.T, gw *mockgateway.Gateway, uri string, body map[string]string) {
	t.Helper()

	rec := gw.Last()
	mockgateway.AssertEndpoint(t, rec, sandboxHost, gatewayPath+uri)
	mockgateway.AssertAuthorized(t, rec, testIdToken, testAppKey)
	mockgateway.AssertBody(t, rec, body)
}
