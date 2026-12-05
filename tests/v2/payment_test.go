//go:build integration

package v2tests

import (
	"net/url"
	"testing"

	"github.com/dreygur/bkashgo/v2/callback"
	"github.com/dreygur/bkashgo/v2/models"
)

const (
	codeInvalidPaymentID   = "2002"
	codeTransactionMissing = "2033"
	payerWallet            = "01770618575"
)

func createPayment(t *testing.T, intent string) *models.CreatePaymentResponse {
	t.Helper()

	bkash := sandbox(t)
	resp, err := bkash.CreatePayment(&models.CreateRequest{
		Mode:                  "0011",
		PayerReference:        payerWallet,
		CallbackURL:           "https://example.com/bkash/callback",
		Amount:                "1",
		Currency:              "BDT",
		Intent:                intent,
		MerchantInvoiceNumber: invoice(intent),
	}, sandboxToken(t, bkash))
	if err != nil {
		t.Fatalf("create payment (%s): %v", intent, err)
	}

	return resp
}

func TestCreatePayment(t *testing.T) {
	resp := createPayment(t, "sale")

	if resp.PaymentID == "" || resp.BkashURL == "" || resp.Signature == "" || resp.TransactionStatus != "Initiated" {
		t.Fatalf("create payment returned %+v", resp)
	}

	t.Run("callback signature", func(t *testing.T) {
		u, err := url.Parse(resp.SuccessCallbackURL)
		if err != nil {
			t.Fatal(err)
		}

		cb := callback.Parse(u.Query())
		if cb.PaymentID != resp.PaymentID || cb.Status != callback.StatusSuccess || !cb.Verify(resp.Signature) {
			t.Errorf("callback %+v does not verify against the create signature", cb)
		}
	})

	t.Run("query payment", func(t *testing.T) {
		bkash := sandbox(t)
		query, err := bkash.QueryPayment(&models.ExecuteRequest{PaymentID: resp.PaymentID}, sandboxToken(t, bkash))
		if err != nil {
			t.Fatal(err)
		}
		if query.TransactionStatus != "Initiated" || query.UserVerificationStatus != "Incomplete" || query.MerchantInvoiceNumber != resp.MerchantInvoiceNumber {
			t.Errorf("query returned %+v", query)
		}
	})
}

func TestCreateAuthorization(t *testing.T) {
	resp := createPayment(t, "authorization")

	if resp.Intent != "authorization" || resp.TransactionStatus != "Initiated" {
		t.Errorf("create authorization returned %+v", resp)
	}
}

// Capture, void, refund status and search need a real completed payment; an
// unknown ID still proves each endpoint and the error mapping.
func TestUnknownIDs(t *testing.T) {
	bkash := sandbox(t)
	token := sandboxToken(t, bkash)
	unknown := &models.ExecuteRequest{PaymentID: "TR0000BOGUS"}

	if _, err := bkash.Capture(unknown, token); gatewayCode(err) != codeInvalidPaymentID {
		t.Errorf("capture: err = %v, want code %s", err, codeInvalidPaymentID)
	}
	if _, err := bkash.Void(unknown, token); gatewayCode(err) != codeInvalidPaymentID {
		t.Errorf("void: err = %v, want code %s", err, codeInvalidPaymentID)
	}
	if _, err := bkash.RefundStatus(&models.RefundRequest{PaymentID: "TR0000BOGUS", TrxID: "BOGUS"}, token); gatewayCode(err) != codeInvalidPaymentID {
		t.Errorf("refund status: err = %v, want code %s", err, codeInvalidPaymentID)
	}
	if _, err := bkash.Search("BOGUS", token); gatewayCode(err) != codeTransactionMissing {
		t.Errorf("search: err = %v, want code %s", err, codeTransactionMissing)
	}
}
