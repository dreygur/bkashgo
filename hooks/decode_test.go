package hooks_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/dreygur/bkashgo/v2/common"
	"github.com/dreygur/bkashgo/v2/hooks"
)

type sample struct {
	PaymentID string `json:"paymentID"`
}

// Replies below are copied from the live sandbox (v1.2 and v2) and the v2 docs.
func TestDecodeGatewayErrors(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		want   common.GatewayError
	}{
		{"v1.2 statusCode", http.StatusOK, `{"statusCode":"2002","statusMessage":"Invalid Payment ID"}`, common.GatewayError{HTTPStatus: 200, Code: "2002", Message: "Invalid Payment ID"}},
		{"v1.2 errorCode", http.StatusOK, `{"errorCode":"2006","errorMessage":"Invalid amount"}`, common.GatewayError{HTTPStatus: 200, Code: "2006", Message: "Invalid amount"}},
		{"v2 externalCode", http.StatusBadRequest, `{"internalCode":"invalid_payment_id","externalCode":"2002","errorMessageEn":"Invalid Payment ID","errorMessageBn":null}`, common.GatewayError{HTTPStatus: 400, Code: "2002", Message: "Invalid Payment ID"}},
		{"v2 token statusCode", http.StatusOK, `{"statusCode":"9999","statusMessage":"System error"}`, common.GatewayError{HTTPStatus: 200, Code: "9999", Message: "System error"}},
		{"api gateway message", http.StatusUnauthorized, `{"message":"Unauthorized"}`, common.GatewayError{HTTPStatus: 401, Message: "Unauthorized"}},
		{"non JSON 502", http.StatusBadGateway, `<html>bad gateway</html>`, common.GatewayError{HTTPStatus: 502, Message: "Bad Gateway"}},
		{"empty 503", http.StatusServiceUnavailable, ``, common.GatewayError{HTTPStatus: 503, Message: "Service Unavailable"}},
		{"JSON 500 without fields", http.StatusInternalServerError, `{}`, common.GatewayError{HTTPStatus: 500, Message: "Internal Server Error"}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var out sample
			err := hooks.Decode(c.status, []byte(c.body), &out)

			var gerr *common.GatewayError
			if !errors.As(err, &gerr) {
				t.Fatalf("err = %v, want *GatewayError", err)
			}
			if *gerr != c.want {
				t.Errorf("got %+v, want %+v", *gerr, c.want)
			}
		})
	}
}

func TestDecodeSuccess(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"v1.2 with statusCode 0000", `{"paymentID":"PAY1","statusCode":"0000","statusMessage":"Successful"}`},
		{"v2 without statusCode", `{"paymentId":"PAY1","transactionStatus":"Initiated"}`},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var out sample
			if err := hooks.Decode(http.StatusOK, []byte(c.body), &out); err != nil {
				t.Fatal(err)
			}
			if out.PaymentID != "PAY1" {
				t.Errorf("PaymentID = %q", out.PaymentID)
			}
		})
	}
}

func TestDecodeBadJSON(t *testing.T) {
	var out sample
	err := hooks.Decode(http.StatusOK, []byte(`<html>`), &out)

	var gerr *common.GatewayError
	if err == nil || errors.As(err, &gerr) {
		t.Errorf("err = %v, want a decode error, not a GatewayError", err)
	}
}

func TestGatewayErrorMessage(t *testing.T) {
	cases := map[string]common.GatewayError{
		"bkash: 2002: Invalid Payment ID": {HTTPStatus: 400, Code: "2002", Message: "Invalid Payment ID"},
		"bkash: http 401: Unauthorized":   {HTTPStatus: 401, Message: "Unauthorized"},
	}
	for want, gerr := range cases {
		if got := gerr.Error(); got != want {
			t.Errorf("Error() = %q, want %q", got, want)
		}
	}
}
