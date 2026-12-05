package methodsv2_test

import (
	"errors"
	"testing"

	"github.com/dreygur/bkashgo/v2/common"
	"github.com/dreygur/bkashgo/v2/internal/mockgateway"
	"github.com/dreygur/bkashgo/v2/models"
)

// Doc sample.
const searchReply = `{"trxId":"DIK80PG0SO","initiationTime":"2026-09-20T14:39:01:000 GMT+0600","completedTime":"2026-09-20T14:39:01:000 GMT+0600","transactionType":"bKash Tokenized Checkout via API","payerAccount":"8801770618575","transactionStatus":"Completed","amount":"20.00","currency":"BDT","organizationAccount":"01770618567","serviceFee":"0.00","payerType":"Customer","maxRefundableAmount":"20"}`

func TestSearch(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(searchReply))

	resp, err := newBkash().Search("DIK80PG0SO", mockToken())
	if err != nil {
		t.Fatal(err)
	}

	assertCall(t, gw, "/general/search-transaction", map[string]string{"trxId": "DIK80PG0SO"})
	if resp.TrxID != "DIK80PG0SO" || resp.TransactionStatus != "Completed" || resp.Amount != "20.00" ||
		resp.CompletedTime != "2026-09-20T14:39:01:000 GMT+0600" || resp.InitiationTime == "" ||
		resp.PayerAccount != "8801770618575" || resp.MaxRefundableAmount != "20" {
		t.Errorf("response decoded as %+v", resp)
	}
}

// Reply recorded from the live v2 sandbox.
func TestSearchNotFound(t *testing.T) {
	mockgateway.Start(t, mockgateway.Reply{Status: 400, Body: `{"internalCode":"transaction_not_found","externalCode":"2033","errorMessageEn":"Transaction Not Found","errorMessageBn":null}`})

	_, err := newBkash().Search("BOGUS", mockToken())

	var gerr *common.GatewayError
	if !errors.As(err, &gerr) || gerr.Code != "2033" {
		t.Errorf("err = %v, want GatewayError 2033", err)
	}
}

func refundRequest() *models.RefundRequest {
	return &models.RefundRequest{
		PaymentID: "TR0011ETVFfrZ1789885992067",
		TrxID:     "DIK80PG0SO",
		Amount:    "10.00",
		SKU:       "PROD9024",
		Reason:    "Wrong Product Received",
	}
}

func TestRefund(t *testing.T) {
	cases := map[string]string{
		"doc sample":         `{"originalTrxId":"DIK80PG0SO","refundTrxId":"DIK50PG0VX","refundTransactionStatus":"Completed","originalTrxAmount":"20","refundAmount":"10.00","currency":"BDT","completedTime":"2026-09-20T14:47:03:555 GMT+0600","sku":"PROD9024","reason":"Wrong Product Received"}`,
		"amounts as numbers": `{"originalTrxId":"DIK80PG0SO","refundTrxId":"DIK50PG0VX","refundTransactionStatus":"Completed","originalTrxAmount":20,"refundAmount":10.00,"currency":"BDT","completedTime":"2026-09-20T14:47:03:555 GMT+0600","sku":"PROD9024","reason":"Wrong Product Received"}`,
	}

	for name, reply := range cases {
		t.Run(name, func(t *testing.T) {
			gw := mockgateway.Start(t, mockgateway.OK(reply))

			resp, err := newBkash().Refund(refundRequest(), mockToken())
			if err != nil {
				t.Fatal(err)
			}

			assertCall(t, gw, "/refund/payment/transaction", map[string]string{
				"paymentId":    "TR0011ETVFfrZ1789885992067",
				"trxId":        "DIK80PG0SO",
				"refundAmount": "10.00",
				"sku":          "PROD9024",
				"reason":       "Wrong Product Received",
			})
			if resp.OriginalTrxID != "DIK80PG0SO" || resp.RefundTrxID != "DIK50PG0VX" || resp.TransactionStatus != "Completed" ||
				resp.OriginalTrxAmount != "20" || resp.Currency != "BDT" || resp.SKU != "PROD9024" || resp.CompletedTime == "" {
				t.Errorf("response decoded as %+v", resp)
			}
			if resp.Amount != "10.00" && resp.Amount != "10" {
				t.Errorf("Amount = %q", resp.Amount)
			}
		})
	}
}

// v2 makes every refund field mandatory, and Refund never doubles as a status call.
func TestRefundValidation(t *testing.T) {
	fields := map[string]func(*models.RefundRequest){
		"paymentId":    func(r *models.RefundRequest) { r.PaymentID = "" },
		"trxId":        func(r *models.RefundRequest) { r.TrxID = "" },
		"refundAmount": func(r *models.RefundRequest) { r.Amount = "" },
		"sku":          func(r *models.RefundRequest) { r.SKU = "" },
		"reason":       func(r *models.RefundRequest) { r.Reason = "" },
	}

	for name, clear := range fields {
		t.Run(name, func(t *testing.T) {
			gw := mockgateway.Start(t, mockgateway.OK(`{}`))

			req := refundRequest()
			clear(req)
			if _, err := newBkash().Refund(req, mockToken()); !errors.Is(err, common.ErrEmptyRequiredField) {
				t.Errorf("err = %v, want ErrEmptyRequiredField", err)
			}
			if calls := gw.Last().Calls; calls != 0 {
				t.Errorf("calls = %d, want 0", calls)
			}
		})
	}
}

func TestRefundStatus(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(`{"originalTrxId":"DIK80PG0SO","originalTrxAmount":"20","originalTrxCompletedTime":"2026-09-20T14:39:02:266 GMT+0600","refundTransactions":[{"refundTrxId":"DIK50PG0VX","refundTransactionStatus":"Completed","refundAmount":"10.00","completedTime":"2026-09-20T14:47:02:000"},{"refundTrxId":"DIK90PG0TJ","refundTransactionStatus":"Completed","refundAmount":"5.00","completedTime":"2026-09-20T14:50:12:000"}]}`))

	resp, err := newBkash().RefundStatus(refundRequest(), mockToken())
	if err != nil {
		t.Fatal(err)
	}

	assertCall(t, gw, "/refund/payment/status", map[string]string{"paymentId": "TR0011ETVFfrZ1789885992067", "trxId": "DIK80PG0SO"})
	if resp.OriginalTrxID != "DIK80PG0SO" || resp.OriginalTrxAmount != "20" || resp.OriginalTrxCompletedTime == "" || len(resp.RefundTransactions) != 2 {
		t.Fatalf("response decoded as %+v", resp)
	}
	want := models.RefundTransaction{RefundTrxID: "DIK90PG0TJ", TransactionStatus: "Completed", Amount: "5.00", CompletedTime: "2026-09-20T14:50:12:000"}
	if got := resp.RefundTransactions[1]; got != want {
		t.Errorf("RefundTransactions[1] = %+v, want %+v", got, want)
	}
}

// Error sample from the v2 Refund Status doc; 3045 is in neither error table.
func TestRefundStatusRejected(t *testing.T) {
	mockgateway.Start(t, mockgateway.Reply{Status: 400, Body: `{"internalCode":"ERROR_REFUND_TRANSACTION_ID_MISMATCH","externalCode":"3045","errorMessageEn":"Invalid TrxID","errorMessageBn":"bn"}`})

	_, err := newBkash().RefundStatus(refundRequest(), mockToken())

	var gerr *common.GatewayError
	if !errors.As(err, &gerr) || gerr.Code != "3045" {
		t.Errorf("err = %v, want GatewayError 3045", err)
	}
}

func TestRefundStatusMissing(t *testing.T) {
	if _, err := newBkash().RefundStatus(&models.RefundRequest{PaymentID: "PAY"}, mockToken()); !errors.Is(err, common.ErrEmptyRequiredField) {
		t.Errorf("err = %v, want ErrEmptyRequiredField", err)
	}
	if _, err := newBkash().Search("", mockToken()); !errors.Is(err, common.ErrEmptyRequiredField) {
		t.Errorf("Search err = %v, want ErrEmptyRequiredField", err)
	}
}

func TestDebugKeepsClient(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(searchReply))

	if _, err := newBkash().Debug(false).Search("DIK80PG0SO", mockToken()); err != nil {
		t.Fatal(err)
	}
	assertCall(t, gw, "/general/search-transaction", map[string]string{"trxId": "DIK80PG0SO"})
}
