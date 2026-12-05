//go:build integration

package tests

import (
	"testing"

	"github.com/dreygur/bkashgo/v2/models"
)

const (
	// bKash returns this until the payer approves the agreement at bkashURL,
	// a step no unattended test can perform.
	codeAgreementNotApproved = "2054"
	codeInvalidPaymentID     = "2002"
)

var (
	createAgreementResponse *models.CreateAgreementResponse
	executeAgreementReponse *models.ExecuteAgreementResponse
	createPaymentResponse   *models.CreatePaymentResponse
)

func TestAgreement(t *testing.T) {
	bkash := sandbox(t)
	token := sandboxToken(t, bkash)

	t.Run("test CreateAgreement", func(t *testing.T) {
		req := &models.CreateRequest{
			Mode:           "0000",
			PayerReference: "dsfsodjf-w3y2sdjf83493-sdhfis",
			CallbackURL:    "https://api.shikho.net/payment",
			Currency:       "BDT",
			Intent:         "sale",
		}
		resp, err := bkash.CreateAgreement(req, token)
		if err != nil {
			t.Fatalf("create agreement: %v", err)
		}

		createAgreementResponse = resp
	})

	t.Run("test ExecuteAgreement", func(t *testing.T) {
		if createAgreementResponse == nil {
			t.Skip("no agreement created")
		}

		req := &models.ExecuteRequest{
			PaymentID: createAgreementResponse.PaymentID,
		}
		resp, err := bkash.ExecuteAgreement(req, token)
		if gatewayCode(err) == codeAgreementNotApproved {
			t.Skip("agreement needs payer approval at bkashURL")
		}
		if err != nil {
			t.Fatalf("execute agreement: %v", err)
		}

		executeAgreementReponse = resp
	})

	t.Run("test CreatePayment", func(t *testing.T) {
		if executeAgreementReponse == nil {
			t.Skip("no executed agreement")
		}

		req := &models.CreateRequest{
			Mode:                    "0001",
			PayerReference:          "01723888888",
			CallbackURL:             "https://shikho.tech/payment",
			AgreementID:             executeAgreementReponse.AgreementID,
			Amount:                  "12",
			Currency:                "BDT",
			Intent:                  "sale",
			MerchantInvoiceNumber:   "Inv0124",
			MerchantAssociationInfo: "MI05MID54RF09123456One",
		}
		resp, err := bkash.CreatePayment(req, token)
		if err != nil {
			t.Fatalf("create payment: %v", err)
		}

		createPaymentResponse = resp
	})

	t.Run("test executePayment", func(t *testing.T) {
		if createPaymentResponse == nil {
			t.Skip("no payment created")
		}

		req := &models.ExecuteRequest{
			PaymentID: createPaymentResponse.PaymentID,
		}
		if _, err := bkash.ExecutePayment(req, token); err != nil {
			t.Fatalf("execute payment: %v", err)
		}
	})
}

// Capture, void and refund status need a real completed payment; an unknown
// ID still proves the endpoint and the error mapping.
func TestUnknownPayment(t *testing.T) {
	bkash := sandbox(t)
	token := sandboxToken(t, bkash)
	unknown := &models.ExecuteRequest{PaymentID: "TR0000BOGUS"}

	if _, err := bkash.Capture(unknown, token); gatewayCode(err) != codeInvalidPaymentID {
		t.Errorf("capture: err = %v, want code %s", err, codeInvalidPaymentID)
	}
	if _, err := bkash.Void(unknown, token); gatewayCode(err) != codeInvalidPaymentID {
		t.Errorf("void: err = %v, want code %s", err, codeInvalidPaymentID)
	}
	if _, err := bkash.RefundStatus(&models.RefundRequest{PaymentID: "TR0000BOGUS", TrxID: "BOGUS"}, token); gatewayCode(err) == "" {
		t.Errorf("refund status: err = %v, want a GatewayError", err)
	}
}
