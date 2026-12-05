package methodsv2

import (
	"context"
	"errors"

	"github.com/dreygur/bkashgo/v2/common"
	"github.com/dreygur/bkashgo/v2/models"
	"github.com/dreygur/bkashgo/v2/utils"
)

// CreatePayment Initiates a payment request. Mode 0011 pays without an
// agreement; mode 0001 charges the agreement in AgreementID.
func (b *Bkash) CreatePayment(request *models.CreateRequest, token *models.TokenResponse) (*models.CreatePaymentResponse, error) {
	if !utils.RequireNonEmpty(b.AppKey, token.IdToken, request.Mode, request.CallbackURL, request.Amount,
		request.Currency, request.Intent, request.MerchantInvoiceNumber) {
		return nil, common.ErrEmptyRequiredField
	}

	payload := paymentCreate{
		CallbackURL:             request.CallbackURL,
		Amount:                  request.Amount,
		Currency:                request.Currency,
		Intent:                  request.Intent,
		MerchantInvoiceNumber:   request.MerchantInvoiceNumber,
		SubMerchantName:         request.SubMerchantName,
		MerchantAssociationInfo: request.MerchantAssociationInfo,
	}

	var uri, ref string
	switch request.Mode {
	case common.MODE_PAYMENT:
		uri, ref = common.BKASH_V2_CREATE_PAYMENT_URI, request.PayerReference
		payload.PayerReference = ref
	case common.MODE_PAYMENT_WITH_AGREEMENT:
		uri, ref = common.BKASH_V2_AGREEMENT_CREATE_PAYMENT_URI, request.AgreementID
		payload.AgreementID = ref
	default:
		return nil, common.ErrInvalidMode
	}
	if ref == "" {
		return nil, common.ErrEmptyRequiredField
	}

	var resp models.CreatePaymentResponse
	if err := b.post(uri, payload, token, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// byAgreement picks the with agreement endpoint and body when AgreementID is set.
func byAgreement(request *models.ExecuteRequest, plain, withAgreement string) (string, interface{}) {
	if request.AgreementID == "" {
		return plain, paymentRef{PaymentID: request.PaymentID}
	}
	return withAgreement, agreementPaymentRef{PaymentID: request.PaymentID, AgreementID: request.AgreementID}
}

// ExecutePayment executes a created payment. bKash says a timed out execute
// must not be retried; it is resolved with QueryPayment instead.
func (b *Bkash) ExecutePayment(request *models.ExecuteRequest, token *models.TokenResponse) (*models.ExecutePaymentResponse, error) {
	if !utils.RequireNonEmpty(b.AppKey, token.IdToken, request.PaymentID) {
		return nil, common.ErrEmptyRequiredField
	}

	uri, payload := byAgreement(request, common.BKASH_V2_EXECUTE_PAYMENT_URI, common.BKASH_V2_AGREEMENT_EXECUTE_PAYMENT_URI)

	var resp models.ExecutePaymentResponse
	err := b.post(uri, payload, token, &resp)
	if errors.Is(err, context.DeadlineExceeded) {
		return b.settle(request, token)
	}
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

func (b *Bkash) settle(request *models.ExecuteRequest, token *models.TokenResponse) (*models.ExecutePaymentResponse, error) {
	query, err := b.QueryPayment(request, token)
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
	if err := b.post(common.BKASH_V2_QUERY_PAYMENT_URI, paymentRef{PaymentID: request.PaymentID}, token, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

func (b *Bkash) confirm(request *models.ExecuteRequest, token *models.TokenResponse, plain, withAgreement string) (*models.CaptureResponse, error) {
	if !utils.RequireNonEmpty(b.AppKey, token.IdToken, request.PaymentID) {
		return nil, common.ErrEmptyRequiredField
	}

	uri, payload := byAgreement(request, plain, withAgreement)

	var resp models.CaptureResponse
	if err := b.post(uri, payload, token, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// Capture charges an authorized payment. bKash says to retry a capture that
// does not respond, so callers must guard against capturing twice.
func (b *Bkash) Capture(request *models.ExecuteRequest, token *models.TokenResponse) (*models.CaptureResponse, error) {
	return b.confirm(request, token, common.BKASH_V2_CAPTURE_URI, common.BKASH_V2_AGREEMENT_CAPTURE_URI)
}

// Void releases an authorized payment back to the customer
func (b *Bkash) Void(request *models.ExecuteRequest, token *models.TokenResponse) (*models.CaptureResponse, error) {
	return b.confirm(request, token, common.BKASH_V2_VOID_URI, common.BKASH_V2_AGREEMENT_VOID_URI)
}
