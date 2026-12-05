package methods

import (
	"github.com/dreygur/bkashgo/v2/common"
	"github.com/dreygur/bkashgo/v2/models"
	"github.com/dreygur/bkashgo/v2/utils"
)

// CreateAgreement Initiates an agreement request for a user
func (b *Bkash) CreateAgreement(request *models.CreateRequest, token *models.TokenResponse) (*models.CreateAgreementResponse, error) {
	if !utils.RequireNonEmpty(b.AppKey, token.IdToken, request.Mode, request.CallbackURL) {
		return nil, common.ErrEmptyRequiredField
	}
	if request.Mode != common.MODE_AGREEMENT {
		return nil, common.ErrInvalidMode
	}

	var resp models.CreateAgreementResponse
	if err := b.post(common.BKASH_CREATE_AGREEMENT_URI, request, token, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// ExecuteAgreement executes the agreement using the paymentID received from CreateAgreementResponse
func (b *Bkash) ExecuteAgreement(request *models.ExecuteRequest, token *models.TokenResponse) (*models.ExecuteAgreementResponse, error) {
	if !utils.RequireNonEmpty(b.AppKey, token.IdToken, request.PaymentID) {
		return nil, common.ErrEmptyRequiredField
	}

	var resp models.ExecuteAgreementResponse
	if err := b.post(common.BKASH_EXECUTE_AGREEMENT_URI, models.ExecuteRequest{PaymentID: request.PaymentID}, token, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// QueryAgreement queries an agreement by agreementID
func (b *Bkash) QueryAgreement(request *models.AgreementRequest, token *models.TokenResponse) (*models.QueryAgreementResponse, error) {
	if !utils.RequireNonEmpty(b.AppKey, token.IdToken, request.AgreementID) {
		return nil, common.ErrEmptyRequiredField
	}

	var resp models.QueryAgreementResponse
	if err := b.post(common.BKASH_QUERY_AGREEMENT_URI, request, token, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// CancelAgreement cancels an agreement by agreementID
func (b *Bkash) CancelAgreement(request *models.CreateRequest, token *models.TokenResponse) (*models.CancelAgreementResponse, error) {
	if !utils.RequireNonEmpty(b.AppKey, token.IdToken, request.AgreementID) {
		return nil, common.ErrEmptyRequiredField
	}

	var resp models.CancelAgreementResponse
	if err := b.post(common.BKASH_CANCEL_AGREEMENT_URI, models.AgreementRequest{AgreementID: request.AgreementID}, token, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}
