//go:build integration

// Package v2tests runs against the bKash v2 sandbox.
package v2tests

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/dreygur/bkashgo/v2"
	"github.com/dreygur/bkashgo/v2/checkout"
	"github.com/dreygur/bkashgo/v2/common"
	"github.com/dreygur/bkashgo/v2/models"
)

const (
	envUsername  = "BKASH_V2_USERNAME"
	envPassword  = "BKASH_V2_PASSWORD"
	envAppKey    = "BKASH_V2_APP_KEY"
	envAppSecret = "BKASH_V2_APP_SECRET"
)

// v2 allows two grant or refresh calls per hour per app, and the public
// sandbox accounts are shared, so the whole package uses one grant.
var (
	grantOnce  sync.Once
	grantToken *models.TokenResponse
	grantErr   error
)

func sandbox(t *testing.T) checkout.Service {
	t.Helper()

	cfg := bkashgo.Config{
		Username:  os.Getenv(envUsername),
		Password:  os.Getenv(envPassword),
		AppKey:    os.Getenv(envAppKey),
		AppSecret: os.Getenv(envAppSecret),
		Version:   bkashgo.V2,
	}
	if cfg.Username == "" || cfg.Password == "" || cfg.AppKey == "" || cfg.AppSecret == "" {
		t.Skipf("set %s, %s, %s and %s to run v2 sandbox tests", envUsername, envPassword, envAppKey, envAppSecret)
	}

	bkash, err := bkashgo.NewBkash(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return bkash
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

// invoice is unique per run so reruns never collide on merchantInvoiceNumber.
func invoice(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}
