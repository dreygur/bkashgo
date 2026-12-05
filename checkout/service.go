// Package checkout holds the contract every bKash API version implements.
package checkout

import "github.com/dreygur/bkashgo/v2/models"

// Service is the tokenized checkout API. Gateway failures come back as
// *common.GatewayError; a nil error means bKash reported success.
type Service interface {
	// GetToken creates a access token using bkash credentials
	GetToken() (*models.TokenResponse, error)
	// RefreshToken refreshes the access token
	RefreshToken(token *models.TokenRequest) (*models.TokenResponse, error)
	// CreateAgreement Initiates an agreement request for an user
	CreateAgreement(request *models.CreateRequest, token *models.TokenResponse) (*models.CreateAgreementResponse, error)
	// ExecuteAgreement executes the agreement. v1.2 needs PaymentID, v2 needs AgreementID.
	ExecuteAgreement(request *models.ExecuteRequest, token *models.TokenResponse) (*models.ExecuteAgreementResponse, error)
	// QueryAgreement queries an agreement by agreementID
	QueryAgreement(request *models.AgreementRequest, token *models.TokenResponse) (*models.QueryAgreementResponse, error)
	// CancelAgreement cancels an agreement by agreementID
	CancelAgreement(request *models.CreateRequest, token *models.TokenResponse) (*models.CancelAgreementResponse, error)

	// CreatePayment Initiates a payment request for an user
	CreatePayment(request *models.CreateRequest, token *models.TokenResponse) (*models.CreatePaymentResponse, error)
	// ExecutePayment executes a created payment; set AgreementID for a payment made with an agreement
	ExecutePayment(request *models.ExecuteRequest, token *models.TokenResponse) (*models.ExecutePaymentResponse, error)
	// QueryPayment queries a payment by paymentID
	QueryPayment(request *models.ExecuteRequest, token *models.TokenResponse) (*models.QueryPaymentResponse, error)

	// Capture charges an authorized payment (intent "authorization")
	Capture(request *models.ExecuteRequest, token *models.TokenResponse) (*models.CaptureResponse, error)
	// Void releases an authorized payment back to the customer
	Void(request *models.ExecuteRequest, token *models.TokenResponse) (*models.CaptureResponse, error)

	// Search for Transactions
	Search(trxID string, token *models.TokenResponse) (*models.SearchTransactionResponse, error)

	// Refund refunds a completed payment, fully or in part
	Refund(r *models.RefundRequest, t *models.TokenResponse) (*models.RefundResponse, error)
	// RefundStatus lists the refunds made against a transaction; only PaymentID and TrxID are read
	RefundStatus(r *models.RefundRequest, t *models.TokenResponse) (*models.RefundStatusResponse, error)

	// This method allows to get RAW JSON for Request/Response
	Debug(enable bool) Service
}
