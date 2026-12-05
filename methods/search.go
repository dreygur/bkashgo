package methods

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

	var resp models.SearchTransactionResponse
	if err := b.post(common.BKASH_SEARCH_TRXN_URI, models.SearchTransactionRequest{TrxID: trxID}, token, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}
