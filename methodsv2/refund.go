package methodsv2

import (
	"github.com/dreygur/bkashgo/v2/common"
	"github.com/dreygur/bkashgo/v2/models"
	"github.com/dreygur/bkashgo/v2/utils"
)

// Search for Transactions
func (b *Bkash) Search(trxID string, token *models.TokenResponse) (*models.SearchTransactionResponse, error) {
	if !utils.RequireNonEmpty(b.AppKey, token.IdToken, trxID) {
		return nil, common.ErrEmptyRequiredField
	}

	var reply searchReply
	if err := b.post(common.BKASH_V2_SEARCH_TRXN_URI, trxRef{TrxID: trxID}, token, &reply); err != nil {
		return nil, err
	}

	resp := reply.SearchTransactionResponse
	resp.CompletedTime = reply.CompletedTime

	return &resp, nil
}

// Refund refunds a completed payment, fully or in part. bKash allows up to 10
// partial refunds within 60 days and rejects a duplicate within 10 minutes.
func (b *Bkash) Refund(request *models.RefundRequest, token *models.TokenResponse) (*models.RefundResponse, error) {
	if !utils.RequireNonEmpty(b.AppKey, token.IdToken, request.PaymentID, request.TrxID, request.Amount, request.SKU, request.Reason) {
		return nil, common.ErrEmptyRequiredField
	}

	payload := refundCreate{
		PaymentID:    request.PaymentID,
		RefundAmount: request.Amount,
		SKU:          request.SKU,
		Reason:       request.Reason,
		TrxID:        request.TrxID,
	}

	var reply refundReply
	if err := b.post(common.BKASH_V2_REFUND_URI, payload, token, &reply); err != nil {
		return nil, err
	}

	return &models.RefundResponse{
		CompletedTime:     reply.CompletedTime,
		TransactionStatus: reply.TransactionStatus,
		OriginalTrxID:     reply.OriginalTrxID,
		RefundTrxID:       reply.RefundTrxID,
		Amount:            string(reply.RefundAmount),
		Currency:          reply.Currency,
		SKU:               reply.SKU,
		Reason:            reply.Reason,
		OriginalTrxAmount: string(reply.OriginalTrxAmount),
	}, nil
}

// RefundStatus lists the refunds made against a transaction
func (b *Bkash) RefundStatus(request *models.RefundRequest, token *models.TokenResponse) (*models.RefundStatusResponse, error) {
	if !utils.RequireNonEmpty(b.AppKey, token.IdToken, request.PaymentID, request.TrxID) {
		return nil, common.ErrEmptyRequiredField
	}

	var reply refundStatusReply
	if err := b.post(common.BKASH_V2_REFUND_STATUS_URI, refundRef{PaymentID: request.PaymentID, TrxID: request.TrxID}, token, &reply); err != nil {
		return nil, err
	}

	refunds := make([]models.RefundTransaction, 0, len(reply.RefundTransactions))
	for _, r := range reply.RefundTransactions {
		refunds = append(refunds, models.RefundTransaction{
			RefundTrxID:       r.RefundTrxID,
			TransactionStatus: r.TransactionStatus,
			Amount:            string(r.RefundAmount),
			CompletedTime:     r.CompletedTime,
		})
	}

	return &models.RefundStatusResponse{
		OriginalTrxID:            reply.OriginalTrxID,
		OriginalTrxAmount:        string(reply.OriginalTrxAmount),
		OriginalTrxCompletedTime: reply.OriginalTrxCompletedTime,
		RefundTransactions:       refunds,
	}, nil
}
