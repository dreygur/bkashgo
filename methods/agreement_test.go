package methods_test

import (
	"errors"
	"testing"

	"github.com/dreygur/bkashgo/v2/common"
	"github.com/dreygur/bkashgo/v2/internal/mockgateway"
	"github.com/dreygur/bkashgo/v2/models"
)

func TestCreateAgreement(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(`{"paymentID":"PAY1","bkashURL":"https://pay.example/PAY1","statusCode":"0000"}`))

	resp, err := newBkash().CreateAgreement(&models.CreateRequest{
		Mode:           "0000",
		PayerReference: "01700000000",
		CallbackURL:    "https://merchant.example/cb",
		Intent:         "sale",
	}, mockToken())
	if err != nil {
		t.Fatal(err)
	}

	assertCall(t, gw, "/create", map[string]string{
		"mode":           "0000",
		"payerReference": "01700000000",
		"callbackURL":    "https://merchant.example/cb",
		"intent":         "sale",
	})
	if resp.PaymentID != "PAY1" || resp.BkashURL != "https://pay.example/PAY1" {
		t.Errorf("response decoded as %+v", resp)
	}
}

// Reply recorded from the live v1.2 sandbox for an unaccepted intent.
func TestCreateAgreementRejected(t *testing.T) {
	mockgateway.Start(t, mockgateway.OK(`{"statusCode":"2008","statusMessage":"Invalid intent."}`))

	resp, err := newBkash().CreateAgreement(&models.CreateRequest{
		Mode:        "0000",
		CallbackURL: "https://merchant.example/cb",
		Intent:      "Shikho Subscription",
	}, mockToken())

	var gerr *common.GatewayError
	if !errors.As(err, &gerr) || gerr.Code != "2008" || gerr.Message != "Invalid intent." {
		t.Fatalf("err = %v, want GatewayError 2008", err)
	}
	if resp != nil {
		t.Errorf("resp = %+v, want nil", resp)
	}
}

func TestCreateAgreementBadMode(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(`{}`))

	_, err := newBkash().CreateAgreement(&models.CreateRequest{
		Mode:        "0001",
		CallbackURL: "https://merchant.example/cb",
	}, mockToken())

	if !errors.Is(err, common.ErrInvalidMode) {
		t.Errorf("err = %v, want ErrInvalidMode", err)
	}
	if calls := gw.Last().Calls; calls != 0 {
		t.Errorf("calls = %d, want 0", calls)
	}
}

func TestCreateAgreementNoCallback(t *testing.T) {
	_, err := newBkash().CreateAgreement(&models.CreateRequest{Mode: "0000"}, mockToken())

	if !errors.Is(err, common.ErrEmptyRequiredField) {
		t.Errorf("err = %v, want ErrEmptyRequiredField", err)
	}
}

func TestExecuteAgreement(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(`{"paymentID":"PAY1","agreementID":"AGR1","agreementStatus":"Completed","statusCode":"0000"}`))

	resp, err := newBkash().ExecuteAgreement(&models.ExecuteRequest{PaymentID: "PAY1", AgreementID: "ignored on v1.2"}, mockToken())
	if err != nil {
		t.Fatal(err)
	}

	assertCall(t, gw, "/execute", map[string]string{"paymentID": "PAY1"})
	if resp.AgreementID != "AGR1" || resp.AgreementStatus != "Completed" {
		t.Errorf("response decoded as %+v", resp)
	}
}

// Reply recorded from the live v1.2 sandbox before the payer approved.
func TestExecuteAgreementNotApproved(t *testing.T) {
	mockgateway.Start(t, mockgateway.OK(`{"statusCode":"2054","statusMessage":"Agreement execution pre-requisite hasn't been met"}`))

	_, err := newBkash().ExecuteAgreement(&models.ExecuteRequest{PaymentID: "PAY1"}, mockToken())

	var gerr *common.GatewayError
	if !errors.As(err, &gerr) || gerr.Code != "2054" {
		t.Errorf("err = %v, want GatewayError 2054", err)
	}
}

func TestQueryAgreement(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(`{"agreementID":"AGR1","agreementStatus":"Completed","statusCode":"0000"}`))

	resp, err := newBkash().QueryAgreement(&models.AgreementRequest{AgreementID: "AGR1"}, mockToken())
	if err != nil {
		t.Fatal(err)
	}

	assertCall(t, gw, "/agreement/status", map[string]string{"agreementID": "AGR1"})
	if resp.AgreementStatus != "Completed" {
		t.Errorf("AgreementStatus = %q", resp.AgreementStatus)
	}
}

func TestCancelAgreement(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(`{"agreementID":"AGR1","agreementStatus":"Cancelled","statusCode":"0000"}`))

	resp, err := newBkash().CancelAgreement(&models.CreateRequest{AgreementID: "AGR1", Amount: "not sent"}, mockToken())
	if err != nil {
		t.Fatal(err)
	}

	assertCall(t, gw, "/agreement/cancel", map[string]string{"agreementID": "AGR1"})
	if resp.AgreementStatus != "Cancelled" {
		t.Errorf("AgreementStatus = %q", resp.AgreementStatus)
	}
}

func TestAgreementMissingID(t *testing.T) {
	bkash := newBkash()
	token := mockToken()

	if _, err := bkash.ExecuteAgreement(&models.ExecuteRequest{}, token); !errors.Is(err, common.ErrEmptyRequiredField) {
		t.Errorf("ExecuteAgreement err = %v", err)
	}
	if _, err := bkash.QueryAgreement(&models.AgreementRequest{}, token); !errors.Is(err, common.ErrEmptyRequiredField) {
		t.Errorf("QueryAgreement err = %v", err)
	}
	if _, err := bkash.CancelAgreement(&models.CreateRequest{}, token); !errors.Is(err, common.ErrEmptyRequiredField) {
		t.Errorf("CancelAgreement err = %v", err)
	}
}
