package methods

import (
	"context"
	"errors"

	"github.com/dreygur/bkashgo/v2/common"
	"github.com/dreygur/bkashgo/v2/models"
	"github.com/dreygur/bkashgo/v2/utils"
)

// CreatePayment Initiates a payment request for an user
func (b *Bkash) CreatePayment(request *models.CreateRequest, token *models.TokenResponse) (*models.CreatePaymentResponse, error) {
	if !utils.RequireNonEmpty(b.AppKey, token.IdToken, request.Mode, request.CallbackURL) {
		return nil, common.ErrEmptyRequiredField
	}
	if request.Mode != common.MODE_PAYMENT_WITH_AGREEMENT && request.Mode != common.MODE_PAYMENT {
		return nil, common.ErrInvalidMode
	}

	var resp models.CreatePaymentResponse
	if err := b.post(common.BKASH_CREATE_PAYMENT_URI, request, token, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// ExecutePayment executes the payment using the paymentID received from CreatePaymentResponse.
// bKash says a timed out execute must not be retried; it is resolved with QueryPayment instead.
func (b *Bkash) ExecutePayment(request *models.ExecuteRequest, token *models.TokenResponse) (*models.ExecutePaymentResponse, error) {
	if !utils.RequireNonEmpty(b.AppKey, token.IdToken, request.PaymentID) {
		return nil, common.ErrEmptyRequiredField
	}

	payload := models.ExecuteRequest{PaymentID: request.PaymentID}

	var resp models.ExecutePaymentResponse
	err := b.post(common.BKASH_EXECUTE_PAYMENT_URI, payload, token, &resp)
	if errors.Is(err, context.DeadlineExceeded) {
		return b.settle(payload, token)
	}
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

func (b *Bkash) settle(request models.ExecuteRequest, token *models.TokenResponse) (*models.ExecutePaymentResponse, error) {
	query, err := b.QueryPayment(&request, token)
	if err != nil {
		return nil, err
	}
	if !query.Settled() {
		return nil, common.ErrTimeout
	}

	return query.AsExecuted(), nil
}

// QueryPayment queries a payment by paymentID
func (b *Bkash) QueryPayment(request *models.ExecuteRequest, token *models.TokenResponse) (*models.QueryPaymentResponse, error) {
	if !utils.RequireNonEmpty(b.AppKey, token.IdToken, request.PaymentID) {
		return nil, common.ErrEmptyRequiredField
	}

	var resp models.QueryPaymentResponse
	if err := b.post(common.BKASH_QUERY_PAYMENT_URI, models.ExecuteRequest{PaymentID: request.PaymentID}, token, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

func (b *Bkash) confirm(uri string, request *models.ExecuteRequest, token *models.TokenResponse) (*models.CaptureResponse, error) {
	if !utils.RequireNonEmpty(b.AppKey, token.IdToken, request.PaymentID) {
		return nil, common.ErrEmptyRequiredField
	}

	var resp models.CaptureResponse
	if err := b.post(uri, models.ExecuteRequest{PaymentID: request.PaymentID}, token, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// Capture charges an authorized payment
func (b *Bkash) Capture(request *models.ExecuteRequest, token *models.TokenResponse) (*models.CaptureResponse, error) {
	return b.confirm(common.BKASH_CAPTURE_URI, request, token)
}

// Void releases an authorized payment back to the customer
func (b *Bkash) Void(request *models.ExecuteRequest, token *models.TokenResponse) (*models.CaptureResponse, error) {
	return b.confirm(common.BKASH_VOID_URI, request, token)
}
