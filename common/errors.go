package common

import "fmt"

// GatewayError is a failure reported by bKash itself, as opposed to a
// transport or decoding error. Code is bKash's error code; it is empty when
// only the API gateway answered (HTTPStatus and Message are still set).
type GatewayError struct {
	HTTPStatus int
	Code       string
	Message    string
}

func (e *GatewayError) Error() string {
	if e.Code == "" {
		return fmt.Sprintf("bkash: http %d: %s", e.HTTPStatus, e.Message)
	}
	return fmt.Sprintf("bkash: %s: %s", e.Code, e.Message)
}
