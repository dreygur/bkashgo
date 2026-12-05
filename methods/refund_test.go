package methods_test

import (
	"errors"
	"testing"

	"github.com/dreygur/bkashgo/v2/common"
	"github.com/dreygur/bkashgo/v2/internal/mockgateway"
	"github.com/dreygur/bkashgo/v2/models"
)

const refundReply = `{"completedTime":"2026-01-01T10:00:00:000 GMT+0600","transactionStatus":"Completed","originalTrxID":"TRX1","refundTrxID":"RTRX1","amount":"5","currency":"BDT","charge":"0.00"}`

func TestRefund(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(refundReply))

	resp, err := newBkash().Refund(&models.RefundRequest{
		PaymentID: "PAY2",
		TrxID:     "TRX1",
		Amount:    "5",
		SKU:       "sku-1",
		Reason:    "duplicate",
	}, mockToken())
	if err != nil {
		t.Fatal(err)
	}

	assertCall(t, gw, "/payment/refund", map[string]string{
		"paymentID": "PAY2",
		"trxID":     "TRX1",
		"amount":    "5",
		"sku":       "sku-1",
		"reason":    "duplicate",
	})
	if resp.RefundTrxID != "RTRX1" || resp.OriginalTrxID != "TRX1" {
		t.Errorf("response decoded as %+v", resp)
	}
}

// Without amount v1.2 answers with refund status instead of refunding, which
// would surprise a caller of Refund.
func TestRefundMissingAmount(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(refundReply))

	_, err := newBkash().Refund(&models.RefundRequest{PaymentID: "PAY2", TrxID: "TRX1"}, mockToken())

	if !errors.Is(err, common.ErrEmptyRequiredField) {
		t.Errorf("err = %v, want ErrEmptyRequiredField", err)
	}
	if calls := gw.Last().Calls; calls != 0 {
		t.Errorf("calls = %d, want 0", calls)
	}
}

func TestRefundStatus(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(refundReply))

	resp, err := newBkash().RefundStatus(&models.RefundRequest{
		PaymentID: "PAY2",
		TrxID:     "TRX1",
		Amount:    "5",
		SKU:       "sku-1",
		Reason:    "must not be sent",
	}, mockToken())
	if err != nil {
		t.Fatal(err)
	}

	assertCall(t, gw, "/payment/refund", map[string]string{"paymentID": "PAY2", "trxID": "TRX1"})
	if resp.OriginalTrxID != "TRX1" || len(resp.RefundTransactions) != 1 {
		t.Fatalf("response decoded as %+v", resp)
	}
	if got := resp.RefundTransactions[0]; got.RefundTrxID != "RTRX1" || got.Amount != "5" || got.TransactionStatus != "Completed" {
		t.Errorf("refund transaction = %+v", got)
	}
}

func TestRefundMissingTrxID(t *testing.T) {
	bkash := newBkash()

	if _, err := bkash.Refund(&models.RefundRequest{PaymentID: "PAY2", Amount: "5"}, mockToken()); !errors.Is(err, common.ErrEmptyRequiredField) {
		t.Errorf("Refund err = %v", err)
	}
	if _, err := bkash.RefundStatus(&models.RefundRequest{PaymentID: "PAY2"}, mockToken()); !errors.Is(err, common.ErrEmptyRequiredField) {
		t.Errorf("RefundStatus err = %v", err)
	}
}
