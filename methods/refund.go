package methods

import (
	"github.com/dreygur/bkashgo/v2/common"
	"github.com/dreygur/bkashgo/v2/models"
	"github.com/dreygur/bkashgo/v2/utils"
)

// Refund refunds a payment. v1.2 serves refund and refund status from one
// endpoint and decides by the presence of amount, so Amount is required here.
func (b *Bkash) Refund(request *models.RefundRequest, token *models.TokenResponse) (*models.RefundResponse, error) {
	if !utils.RequireNonEmpty(b.AppKey, token.IdToken, request.PaymentID, request.TrxID, request.Amount) {
		return nil, common.ErrEmptyRequiredField
	}

	var resp models.RefundResponse
	if err := b.post(common.BKASH_REFUND_URI, request, token, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// RefundStatus checks the refund made against a transaction. The body is
// built fresh: a stray amount would make v1.2 issue a real refund.
func (b *Bkash) RefundStatus(request *models.RefundRequest, token *models.TokenResponse) (*models.RefundStatusResponse, error) {
	if !utils.RequireNonEmpty(b.AppKey, token.IdToken, request.PaymentID, request.TrxID) {
		return nil, common.ErrEmptyRequiredField
	}

	payload := models.RefundRequest{PaymentID: request.PaymentID, TrxID: request.TrxID}

	var resp models.RefundResponse
	if err := b.post(common.BKASH_REFUND_URI, payload, token, &resp); err != nil {
		return nil, err
	}

	return &models.RefundStatusResponse{
		OriginalTrxID: resp.OriginalTrxID,
		RefundTransactions: []models.RefundTransaction{{
			RefundTrxID:       resp.RefundTrxID,
			TransactionStatus: resp.TransactionStatus,
			Amount:            resp.Amount,
			Charge:            resp.Charge,
			CompletedTime:     resp.CompletedTime,
		}},
	}, nil
}
