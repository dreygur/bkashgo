// Package callback reads the redirect bKash sends to callbackURL after the
// customer leaves the bKash page.
//
// The signature only ties a callback to a payment or agreement you created:
// compare it with the Signature from the create response. It does not prove
// the payment went through, and Status comes from the URL, so anyone can
// forge it. Always execute or query the payment before fulfilling an order.
package callback

import (
	"crypto/subtle"
	"net/url"
)

// Status is the outcome bKash appends to callbackURL.
type Status string

const (
	StatusSuccess Status = "success"
	StatusFailure Status = "failure"
	StatusCancel  Status = "cancel"
)

// Query keys as bKash sends them: paymentID keeps v1.2 casing in v2 too,
// while agreement callbacks use agreementId.
const (
	keyPaymentID   = "paymentID"
	keyAgreementID = "agreementId"
	keyStatus      = "status"
	keySignature   = "signature"
)

// Callback is one parsed bKash redirect.
type Callback struct {
	PaymentID   string
	AgreementID string
	Status      Status
	Signature   string
}

// Parse reads a callback from the redirect's query parameters.
func Parse(q url.Values) Callback {
	return Callback{
		PaymentID:   q.Get(keyPaymentID),
		AgreementID: q.Get(keyAgreementID),
		Status:      Status(q.Get(keyStatus)),
		Signature:   q.Get(keySignature),
	}
}

// Verify reports whether the callback carries expected, the Signature stored
// from the create response. An empty signature on either side never matches.
func (c Callback) Verify(expected string) bool {
	if c.Signature == "" || expected == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(c.Signature), []byte(expected)) == 1
}
