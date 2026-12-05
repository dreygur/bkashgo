package methods_test

import (
	"errors"
	"testing"

	"github.com/dreygur/bkashgo/v2/common"
	"github.com/dreygur/bkashgo/v2/internal/mockgateway"
	"github.com/dreygur/bkashgo/v2/models"
)

const (
	executePath = gatewayPath + "/execute"
	queryPath   = gatewayPath + "/payment/status"
)

func TestCreatePayment(t *testing.T) {
	for _, mode := range []string{"0001", "0011"} {
		t.Run(mode, func(t *testing.T) {
			gw := mockgateway.Start(t, mockgateway.OK(`{"paymentID":"PAY2","bkashURL":"https://pay.example/PAY2","amount":"12","statusCode":"0000"}`))

			resp, err := newBkash().CreatePayment(&models.CreateRequest{
				Mode:                  mode,
				CallbackURL:           "https://merchant.example/cb",
				AgreementID:           "AGR1",
				Amount:                "12",
				Currency:              "BDT",
				Intent:                "sale",
				MerchantInvoiceNumber: "Inv1",
			}, mockToken())
			if err != nil {
				t.Fatal(err)
			}

			assertCall(t, gw, "/create", map[string]string{
				"mode":                  mode,
				"callbackURL":           "https://merchant.example/cb",
				"agreementID":           "AGR1",
				"amount":                "12",
				"currency":              "BDT",
				"intent":                "sale",
				"merchantInvoiceNumber": "Inv1",
			})
			if resp.PaymentID != "PAY2" || resp.Amount != "12" {
				t.Errorf("response decoded as %+v", resp)
			}
		})
	}
}

func TestCreatePaymentBadMode(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(`{}`))

	_, err := newBkash().CreatePayment(&models.CreateRequest{
		Mode:        "0000",
		CallbackURL: "https://merchant.example/cb",
	}, mockToken())

	if !errors.Is(err, common.ErrInvalidMode) {
		t.Errorf("err = %v, want ErrInvalidMode", err)
	}
	if calls := gw.Last().Calls; calls != 0 {
		t.Errorf("calls = %d, want 0", calls)
	}
}

func TestExecutePayment(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(`{"paymentID":"PAY2","trxID":"TRX1","amount":"12","transactionStatus":"Completed","statusCode":"0000"}`))

	resp, err := newBkash().ExecutePayment(&models.ExecuteRequest{PaymentID: "PAY2", AgreementID: "ignored on v1.2"}, mockToken())
	if err != nil {
		t.Fatal(err)
	}

	assertCall(t, gw, "/execute", map[string]string{"paymentID": "PAY2"})
	if resp.TrxID != "TRX1" || resp.Amount != "12" || resp.TransactionStatus != "Completed" {
		t.Errorf("response decoded as %+v", resp)
	}
}

func TestExecutePaymentTimeout(t *testing.T) {
	cases := []struct {
		name    string
		query   string
		wantErr error
		wantTrx string
	}{
		{"completed", `{"paymentID":"PAY2","trxID":"TRX1","transactionStatus":"Completed","statusCode":"0000"}`, nil, "TRX1"},
		{"authorized", `{"paymentID":"PAY2","trxID":"TRX2","transactionStatus":"Authorized","statusCode":"0000"}`, nil, "TRX2"},
		{"initiated", `{"paymentID":"PAY2","transactionStatus":"Initiated","statusCode":"0000"}`, common.ErrTimeout, ""},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			gw := mockgateway.StartRoutes(t, map[string]mockgateway.Reply{
				executePath: {Timeout: true},
				queryPath:   mockgateway.OK(c.query),
			}, mockgateway.Reply{Status: 404})

			resp, err := newBkash().ExecutePayment(&models.ExecuteRequest{PaymentID: "PAY2"}, mockToken())

			if !errors.Is(err, c.wantErr) {
				t.Fatalf("err = %v, want %v", err, c.wantErr)
			}
			if rec := gw.Last(); rec.Calls != 2 || rec.Path != queryPath {
				t.Errorf("calls = %d, last path %q; want execute then query", rec.Calls, rec.Path)
			}
			if c.wantErr == nil && resp.TrxID != c.wantTrx {
				t.Errorf("TrxID = %q, want %q", resp.TrxID, c.wantTrx)
			}
		})
	}
}

func TestQueryPayment(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(`{"paymentID":"PAY2","trxID":"TRX1","mode":"0001","transactionStatus":"Initiated","verificationStatus":"Incomplete","merchantInvoice":"Inv1","statusCode":"0000"}`))

	resp, err := newBkash().QueryPayment(&models.ExecuteRequest{PaymentID: "PAY2"}, mockToken())
	if err != nil {
		t.Fatal(err)
	}

	assertCall(t, gw, "/payment/status", map[string]string{"paymentID": "PAY2"})
	if resp.TrxID != "TRX1" || resp.Mode != "0001" || resp.TransactionStatus != "Initiated" ||
		resp.UserVerificationStatus != "Incomplete" || resp.MerchantInvoiceNumber != "Inv1" {
		t.Errorf("response decoded as %+v", resp)
	}
}

func TestCaptureVoid(t *testing.T) {
	cases := []struct {
		uri  string
		call func(*models.ExecuteRequest, *models.TokenResponse) (*models.CaptureResponse, error)
	}{
		{"/payment/confirm/capture", newBkash().Capture},
		{"/payment/confirm/void", newBkash().Void},
	}

	for _, c := range cases {
		t.Run(c.uri, func(t *testing.T) {
			gw := mockgateway.Start(t, mockgateway.OK(`{"paymentID":"PAY2","trxID":"TRX1","transactionStatus":"Completed","statusCode":"0000"}`))

			resp, err := c.call(&models.ExecuteRequest{PaymentID: "PAY2", AgreementID: "ignored on v1.2"}, mockToken())
			if err != nil {
				t.Fatal(err)
			}

			assertCall(t, gw, c.uri, map[string]string{"paymentID": "PAY2"})
			if resp.TrxID != "TRX1" || resp.TransactionStatus != "Completed" {
				t.Errorf("response decoded as %+v", resp)
			}
		})
	}
}

// Reply recorded from the live v1.2 sandbox for an unknown payment.
func TestCaptureRejected(t *testing.T) {
	mockgateway.Start(t, mockgateway.OK(`{"statusCode":"2002","statusMessage":"Invalid Payment ID"}`))

	_, err := newBkash().Capture(&models.ExecuteRequest{PaymentID: "TR0000BOGUS"}, mockToken())

	var gerr *common.GatewayError
	if !errors.As(err, &gerr) || gerr.Code != "2002" {
		t.Errorf("err = %v, want GatewayError 2002", err)
	}
}

func TestPaymentMissingID(t *testing.T) {
	bkash := newBkash()
	token := mockToken()

	if _, err := bkash.ExecutePayment(&models.ExecuteRequest{}, token); !errors.Is(err, common.ErrEmptyRequiredField) {
		t.Errorf("ExecutePayment err = %v", err)
	}
	if _, err := bkash.QueryPayment(&models.ExecuteRequest{}, token); !errors.Is(err, common.ErrEmptyRequiredField) {
		t.Errorf("QueryPayment err = %v", err)
	}
	if _, err := bkash.Capture(&models.ExecuteRequest{}, token); !errors.Is(err, common.ErrEmptyRequiredField) {
		t.Errorf("Capture err = %v", err)
	}
	if _, err := bkash.Void(&models.ExecuteRequest{}, token); !errors.Is(err, common.ErrEmptyRequiredField) {
		t.Errorf("Void err = %v", err)
	}
}
