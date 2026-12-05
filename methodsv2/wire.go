package methodsv2

import (
	"encoding/json"
	"strconv"

	"github.com/dreygur/bkashgo/v2/models"
)

// Request bodies with exact v2 keys. v2 rejects unknown keys, so the v1.2
// shaped shared models are never sent as they are.

type agreementCreate struct {
	PayerReference string `json:"payerReference"`
	CallbackURL    string `json:"callbackURL"`
}

type agreementRef struct {
	AgreementID string `json:"agreementId"`
}

type paymentRef struct {
	PaymentID string `json:"paymentId"`
}

type agreementPaymentRef struct {
	PaymentID   string `json:"paymentId"`
	AgreementID string `json:"agreementId"`
}

type paymentCreate struct {
	PayerReference          string `json:"payerReference,omitempty"`
	AgreementID             string `json:"agreementId,omitempty"`
	CallbackURL             string `json:"callbackURL"`
	Amount                  string `json:"amount"`
	Currency                string `json:"currency"`
	Intent                  string `json:"intent"`
	MerchantInvoiceNumber   string `json:"merchantInvoiceNumber"`
	SubMerchantName         string `json:"subMerchantName,omitempty"`
	MerchantAssociationInfo string `json:"merchantAssociationInfo,omitempty"`
}

type trxRef struct {
	TrxID string `json:"trxId"`
}

type refundCreate struct {
	PaymentID    string `json:"paymentId"`
	RefundAmount string `json:"refundAmount"`
	SKU          string `json:"sku"`
	Reason       string `json:"reason"`
	TrxID        string `json:"trxId"`
}

type refundRef struct {
	PaymentID string `json:"paymentId"`
	TrxID     string `json:"trxId"`
}

// flexString accepts a JSON string or number: the v2 tables type amounts and
// expires_in one way while the samples send them the other.
type flexString string

func (f *flexString) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*f = flexString(s)
		return nil
	}

	var n json.Number
	if err := json.Unmarshal(data, &n); err != nil {
		return err
	}
	*f = flexString(n.String())
	return nil
}

// Reply bodies, only where v2 keys differ from the shared models beyond case.

type tokenReply struct {
	IdToken      string     `json:"id_token"`
	RefreshToken string     `json:"refresh_token"`
	ExpiresIn    flexString `json:"expires_in"`
	TokenType    string     `json:"token_type"`
	StatusCode   string     `json:"statusCode"`
	StatusMsg    string     `json:"statusMessage"`
}

func (r *tokenReply) expiresIn() (int, error) {
	if r.ExpiresIn == "" {
		return 0, nil
	}
	return strconv.Atoi(string(r.ExpiresIn))
}

type refundReply struct {
	OriginalTrxID     string     `json:"originalTrxId"`
	RefundTrxID       string     `json:"refundTrxId"`
	TransactionStatus string     `json:"refundTransactionStatus"`
	OriginalTrxAmount flexString `json:"originalTrxAmount"`
	RefundAmount      flexString `json:"refundAmount"`
	Currency          string     `json:"currency"`
	CompletedTime     string     `json:"completedTime"`
	SKU               string     `json:"sku"`
	Reason            string     `json:"reason"`
}

type refundItem struct {
	RefundTrxID       string     `json:"refundTrxId"`
	TransactionStatus string     `json:"refundTransactionStatus"`
	RefundAmount      flexString `json:"refundAmount"`
	CompletedTime     string     `json:"completedTime"`
}

type refundStatusReply struct {
	OriginalTrxID            string       `json:"originalTrxId"`
	OriginalTrxAmount        flexString   `json:"originalTrxAmount"`
	OriginalTrxCompletedTime string       `json:"originalTrxCompletedTime"`
	RefundTransactions       []refundItem `json:"refundTransactions"`
}

// searchReply adds the one key v2 renamed: completed_time became completedTime.
type searchReply struct {
	models.SearchTransactionResponse
	CompletedTime string `json:"completedTime"`
}
