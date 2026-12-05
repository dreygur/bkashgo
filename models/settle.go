package models

// Transaction states that mean an execute went through. Authorized is the end
// state of an execute with intent "authorization".
const (
	transactionCompleted  = "Completed"
	transactionAuthorized = "Authorized"
)

// Settled reports whether the queried payment was executed, which is how a
// timed out execute is resolved.
func (q *QueryPaymentResponse) Settled() bool {
	return q.TransactionStatus == transactionCompleted || q.TransactionStatus == transactionAuthorized
}

// AsExecuted presents a settled query as the execute reply that timed out.
func (q *QueryPaymentResponse) AsExecuted() *ExecutePaymentResponse {
	return &ExecutePaymentResponse{
		PaymentID:             q.PaymentID,
		AgreementID:           q.AgreementID,
		PayerReference:        q.PayerReference,
		PayerAccount:          q.PayerAccount,
		PayerType:             q.PayerType,
		PaymentExecuteTime:    q.PaymentExecuteTime,
		TrxID:                 q.TrxID,
		TransactionStatus:     q.TransactionStatus,
		Amount:                q.Amount,
		Currency:              q.Currency,
		Intent:                q.Intent,
		MerchantInvoiceNumber: q.MerchantInvoiceNumber,
		SubMerchantName:       q.SubMerchantName,
		MaxRefundableAmount:   q.MaxRefundableAmount,
		StatusCode:            q.StatusCode,
		StatusMessage:         q.StatusMessage,
	}
}
