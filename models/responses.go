package models

// Error response
type BkashError struct {
	ErrorCode    string `json:"errorCode,omitempty"`
	ErrorMessage string `json:"errorMessage,omitempty"`
}

// Grant/Refresh Token Response
type TokenResponse struct {
	ExpiresIn     int    `json:"expires_in,omitempty"`
	IdToken       string `json:"id_token,omitempty"`
	RefreshToken  string `json:"refresh_token,omitempty"`
	TokenType     string `json:"token_type,omitempty"`
	StatusCode    string `json:"statusCode,omitempty"`
	StatusMessage string `json:"statusMessage,omitempty"`
}

type CreateAgreementValidationResponse struct {
	PaymentID string `json:"paymentID,omitempty"`
	Status    string `json:"status,omitempty"`
}

// Create Agreement Response
type CreateAgreementResponse struct {
	PaymentID            string `json:"paymentID,omitempty"`
	BkashURL             string `json:"bkashURL,omitempty"`
	CallbackURL          string `json:"callbackURL,omitempty"`
	SuccessCallbackURL   string `json:"successCallbackURL,omitempty"`
	FailureCallbackURL   string `json:"failureCallbackURL,omitempty"`
	CancelledCallbackURL string `json:"cancelledCallbackURL,omitempty"`
	AgreementID          string `json:"agreementID,omitempty"`
	AgreementStatus      string `json:"agreementStatus,omitempty"`
	AgreementCreateTime  string `json:"agreementCreateTime,omitempty"`
	PayerReference       string `json:"payerReference,omitempty"`
	Signature            string `json:"signature,omitempty"`
	StatusCode           string `json:"statusCode,omitempty"`
	StatusMessage        string `json:"statusMessage,omitempty"`
}

// Execute Agreement Response
type ExecuteAgreementResponse struct {
	PaymentID            string `json:"paymentID,omitempty"`
	AgreementID          string `json:"agreementID,omitempty"`
	CustomerMsisdn       string `json:"customerMsisdn,omitempty"`
	PayerReference       string `json:"payerReference,omitempty"`
	AgreementExecuteTime string `json:"agreementExecuteTime,omitempty"`
	AgreementStatus      string `json:"agreementStatus,omitempty"`
	PayerAccount         string `json:"payerAccount,omitempty"`
	PayerType            string `json:"payerType,omitempty"`
	StatusCode           string `json:"statusCode,omitempty"`
	StatusMessage        string `json:"statusMessage,omitempty"`
}

// Query Agreement Response
type QueryAgreementResponse struct {
	PaymentID            string `json:"paymentID,omitempty"`
	AgreementID          string `json:"agreementID,omitempty"`
	PayerReference       string `json:"payerReference,omitempty"`
	CustomerMsisdn       string `json:"customerMsisdn,omitempty"`
	AgreementCreateTime  string `json:"agreementCreateTime,omitempty"`
	AgreementExecuteTime string `json:"agreementExecuteTime,omitempty"`
	AgreementVoidTime    string `json:"agreementVoidTime,omitempty"`
	AgreementStatus      string `json:"agreementStatus,omitempty"`
	PayerAccount         string `json:"payerAccount,omitempty"`
	PayerType            string `json:"payerType,omitempty"`
	VerificationStatus   string `json:"verificationStatus,omitempty"`
	StatusCode           string `json:"statusCode,omitempty"`
	StatusMessage        string `json:"statusMessage,omitempty"`
}

// Cancel Agreement Response
type CancelAgreementResponse struct {
	PaymentID         string `json:"paymentID,omitempty"`
	AgreementID       string `json:"agreementID,omitempty"`
	PayerReference    string `json:"payerReference,omitempty"`
	AgreementVoidTime string `json:"agreementVoidTime,omitempty"`
	AgreementStatus   string `json:"agreementStatus,omitempty"`
	StatusCode        string `json:"statusCode,omitempty"`
	StatusMessage     string `json:"statusMessage,omitempty"`
}

// Create Payment Response
type CreatePaymentResponse struct {
	PaymentID             string `json:"paymentID,omitempty"`
	AgreementID           string `json:"agreementID,omitempty"`
	PaymentCreateTime     string `json:"paymentCreateTime,omitempty"`
	TransactionStatus     string `json:"transactionStatus,omitempty"`
	Amount                string `json:"amount,omitempty"`
	Currency              string `json:"currency,omitempty"`
	Intent                string `json:"intent,omitempty"`
	MerchantInvoiceNumber string `json:"merchantInvoiceNumber,omitempty"`
	BkashURL              string `json:"bkashURL,omitempty"`
	CallbackURL           string `json:"callbackURL,omitempty"`
	SuccessCallbackURL    string `json:"successCallbackURL,omitempty"`
	FailureCallbackURL    string `json:"failureCallbackURL,omitempty"`
	CancelledCallbackURL  string `json:"cancelledCallbackURL,omitempty"`
	Signature             string `json:"signature,omitempty"`
	StatusCode            string `json:"statusCode,omitempty"`
	StatusMessage         string `json:"statusMessage,omitempty"`
}

// Execute Payment Response
type ExecutePaymentResponse struct {
	PaymentID             string `json:"paymentID,omitempty"`
	AgreementID           string `json:"agreementID,omitempty"`
	CustomerMsisdn        string `json:"customerMsisdn,omitempty"`
	PayerReference        string `json:"payerReference,omitempty"`
	AgreementExecuteTime  string `json:"agreementExecuteTime,omitempty"`
	AgreementStatus       string `json:"agreementStatus,omitempty"`
	PaymentExecuteTime    string `json:"paymentExecuteTime,omitempty"`
	TrxID                 string `json:"trxID,omitempty"`
	TransactionStatus     string `json:"transactionStatus,omitempty"`
	Amount                string `json:"amount,omitempty"`
	Currency              string `json:"currency,omitempty"`
	Intent                string `json:"intent,omitempty"`
	MerchantInvoiceNumber string `json:"merchantInvoiceNumber,omitempty"`
	PayerAccount          string `json:"payerAccount,omitempty"`
	PayerType             string `json:"payerType,omitempty"`
	SubMerchantName       string `json:"subMerchantName,omitempty"`
	MaxRefundableAmount   string `json:"maxRefundableAmount,omitempty"`
	StatusCode            string `json:"statusCode,omitempty"`
	StatusMessage         string `json:"statusMessage,omitempty"`
}

// Query Payment Response
type QueryPaymentResponse struct {
	PaymentID              string `json:"paymentID,omitempty"`
	Mode                   string `json:"mode,omitempty"`
	PayerReference         string `json:"payerReference,omitempty"`
	PaymentCreateTime      string `json:"paymentCreateTime,omitempty"`
	PaymentExecuteTime     string `json:"paymentExecuteTime,omitempty"`
	TrxID                  string `json:"trxID,omitempty"`
	TransactionStatus      string `json:"transactionStatus,omitempty"`
	Amount                 string `json:"amount,omitempty"`
	Currency               string `json:"currency,omitempty"`
	Intent                 string `json:"intent,omitempty"`
	MerchantInvoiceNumber  string `json:"merchantInvoice,omitempty"`
	UserVerificationStatus string `json:"verificationStatus,omitempty"`
	PayerAccount           string `json:"payerAccount,omitempty"`
	PayerType              string `json:"payerType,omitempty"`
	SubMerchantName        string `json:"subMerchantName,omitempty"`
	MaxRefundableAmount    string `json:"maxRefundableAmount,omitempty"`
	PaymentUpdateTime      string `json:"paymentUpdateTime,omitempty"`
	ServiceFee             string `json:"serviceFee,omitempty"`
	AgreementID            string `json:"agreementID,omitempty"`
	AgreementStatus        string `json:"agreementStatus,omitempty"`
	StatusCode             string `json:"statusCode,omitempty"`
	StatusMessage          string `json:"statusMessage,omitempty"`
}

// Search Transaction Response
type SearchTransactionResponse struct {
	Amount                string `json:"amount,omitempty"`
	CompletedTime         string `json:"completed_time,omitempty"`
	Currency              string `json:"currency,omitempty"`
	CustomerMsisdn        string `json:"customerMsisdn,omitempty"`
	InitiationTime        string `json:"initiationTime,omitempty"`
	OrganizationShortCode string `json:"organizationShortCode,omitempty"`
	TransactionReference  string `json:"transactionReference,omitempty"`
	TransactionStatus     string `json:"transactionStatus,omitempty"`
	TransactionType       string `json:"transactionType,omitempty"`
	PayerAccount          string `json:"payerAccount,omitempty"`
	PayerType             string `json:"payerType,omitempty"`
	ServiceFee            string `json:"serviceFee,omitempty"`
	MaxRefundableAmount   string `json:"maxRefundableAmount,omitempty"`
	StatusCode            string `json:"statusCode,omitempty"`
	StatusMessage         string `json:"statusMessage,omitempty"`
	TrxID                 string `json:"trxID,omitempty"`
}

// Refund Transaction/Status Response
type RefundResponse struct {
	CompletedTime     string `json:"completedTime,omitempty"`
	TransactionStatus string `json:"transactionStatus,omitempty"`
	OriginalTrxID     string `json:"originalTrxID,omitempty"`
	RefundTrxID       string `json:"refundTrxID,omitempty"`
	Amount            string `json:"amount,omitempty"`
	Currency          string `json:"currency,omitempty"`
	Charge            string `json:"charge,omitempty"`
	SKU               string `json:"sku,omitempty"`
	Reason            string `json:"reason,omitempty"`
	OriginalTrxAmount string `json:"originalTrxAmount,omitempty"`
}

// Capture/Void Response
type CaptureResponse struct {
	PaymentID         string `json:"paymentID,omitempty"`
	AgreementID       string `json:"agreementID,omitempty"`
	TrxID             string `json:"trxID,omitempty"`
	CreateTime        string `json:"createTime,omitempty"`
	UpdateTime        string `json:"updateTime,omitempty"`
	TransactionStatus string `json:"transactionStatus,omitempty"`
	StatusCode        string `json:"statusCode,omitempty"`
	StatusMessage     string `json:"statusMessage,omitempty"`
}

// One refund made against a transaction
type RefundTransaction struct {
	RefundTrxID       string `json:"refundTrxID,omitempty"`
	TransactionStatus string `json:"transactionStatus,omitempty"`
	Amount            string `json:"amount,omitempty"`
	Charge            string `json:"charge,omitempty"`
	CompletedTime     string `json:"completedTime,omitempty"`
}

// Refund Status Response
type RefundStatusResponse struct {
	OriginalTrxID            string              `json:"originalTrxID,omitempty"`
	OriginalTrxAmount        string              `json:"originalTrxAmount,omitempty"`
	OriginalTrxCompletedTime string              `json:"originalTrxCompletedTime,omitempty"`
	RefundTransactions       []RefundTransaction `json:"refundTransactions,omitempty"`
}
