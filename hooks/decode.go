package hooks

import (
	"encoding/json"
	"net/http"

	"github.com/dreygur/bkashgo/v2/common"
)

const codeSuccess = "0000"

// envelope holds every field either API version uses to report a failure.
// The versions never share a field, so one set of rules serves both:
//
//	v1.2      HTTP 200  {statusCode, statusMessage} or {errorCode, errorMessage}
//	v2        HTTP 4xx  {externalCode, errorMessageEn, ...}
//	v2 token  HTTP 200  {statusCode, statusMessage}
//	gateway   HTTP 4xx  {message}
type envelope struct {
	StatusCode     string `json:"statusCode"`
	StatusMessage  string `json:"statusMessage"`
	ErrorCode      string `json:"errorCode"`
	ErrorMessage   string `json:"errorMessage"`
	ExternalCode   string `json:"externalCode"`
	ErrorMessageEn string `json:"errorMessageEn"`
	Message        string `json:"message"`
}

func (e *envelope) gatewayError(status int) *common.GatewayError {
	switch {
	case e.ExternalCode != "":
		return &common.GatewayError{HTTPStatus: status, Code: e.ExternalCode, Message: e.ErrorMessageEn}
	case e.ErrorCode != "":
		return &common.GatewayError{HTTPStatus: status, Code: e.ErrorCode, Message: e.ErrorMessage}
	case e.StatusCode != "" && e.StatusCode != codeSuccess:
		return &common.GatewayError{HTTPStatus: status, Code: e.StatusCode, Message: e.StatusMessage}
	case !isSuccess(status):
		return &common.GatewayError{HTTPStatus: status, Message: orStatusText(e.Message, status)}
	}
	return nil
}

func orStatusText(msg string, status int) string {
	if msg != "" {
		return msg
	}
	return http.StatusText(status)
}

func isSuccess(status int) bool {
	return status >= http.StatusOK && status < http.StatusMultipleChoices
}

// Decode turns a bKash reply into out, or into a *common.GatewayError when
// bKash reports a failure. A non 2xx reply is always a GatewayError, even when
// its body is empty or not JSON.
func Decode(status int, body []byte, out interface{}) error {
	var env envelope
	if err := json.Unmarshal(body, &env); err != nil {
		if !isSuccess(status) {
			return &common.GatewayError{HTTPStatus: status, Message: http.StatusText(status)}
		}
		return err
	}

	if gerr := env.gatewayError(status); gerr != nil {
		return gerr
	}

	return json.Unmarshal(body, out)
}
