//go:build integration

package tests

import (
	"errors"
	"os"
	"sync"
	"testing"

	"github.com/dreygur/bkashgo/v2"
	"github.com/dreygur/bkashgo/v2/checkout"
	"github.com/dreygur/bkashgo/v2/common"
	"github.com/dreygur/bkashgo/v2/models"
)

const (
	envUsername  = "BKASH_USERNAME"
	envPassword  = "BKASH_PASSWORD"
	envAppKey    = "BKASH_APP_KEY"
	envAppSecret = "BKASH_APP_SECRET"
	envTrxID     = "BKASH_TRX_ID"
)

// One grant per test binary: bKash limits token calls per hour, and the
// public sandbox accounts are shared.
var (
	grantOnce  sync.Once
	grantToken *models.TokenResponse
	grantErr   error
)

// sandbox skips rather than fails without credentials: GitHub withholds
// secrets from fork pull requests.
func sandbox(t *testing.T) checkout.Service {
	t.Helper()

	username := os.Getenv(envUsername)
	password := os.Getenv(envPassword)
	appKey := os.Getenv(envAppKey)
	appSecret := os.Getenv(envAppSecret)
	if username == "" || password == "" || appKey == "" || appSecret == "" {
		t.Skipf("set %s, %s, %s and %s to run sandbox tests", envUsername, envPassword, envAppKey, envAppSecret)
	}

	return bkashgo.GetBkash(username, password, appKey, appSecret, false)
}

func sandboxToken(t *testing.T, bkash checkout.Service) *models.TokenResponse {
	t.Helper()

	grantOnce.Do(func() {
		grantToken, grantErr = bkash.GetToken()
	})
	if grantErr != nil {
		t.Fatalf("grant token: %v", grantErr)
	}

	return grantToken
}

func gatewayCode(err error) string {
	var gerr *common.GatewayError
	if errors.As(err, &gerr) {
		return gerr.Code
	}
	return ""
}
