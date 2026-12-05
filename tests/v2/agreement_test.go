//go:build integration

package v2tests

import (
	"testing"

	"github.com/dreygur/bkashgo/v2/models"
)

func TestAgreement(t *testing.T) {
	bkash := sandbox(t)
	token := sandboxToken(t, bkash)

	created, err := bkash.CreateAgreement(&models.CreateRequest{
		Mode:           "0000",
		PayerReference: payerWallet,
		CallbackURL:    "https://example.com/bkash/agreement",
	}, token)
	if err != nil {
		t.Fatalf("create agreement: %v", err)
	}
	if created.AgreementID == "" || created.BkashURL == "" || created.Signature == "" {
		t.Fatalf("create agreement returned %+v", created)
	}

	t.Run("execute before approval", func(t *testing.T) {
		_, err := bkash.ExecuteAgreement(&models.ExecuteRequest{AgreementID: created.AgreementID}, token)
		if err == nil {
			t.Fatal("execute succeeded without payer approval")
		}
		if gatewayCode(err) == "" {
			t.Fatalf("execute: err = %v, want a GatewayError", err)
		}
		t.Skipf("agreement needs payer approval at bkashURL (%v)", err)
	})
}
