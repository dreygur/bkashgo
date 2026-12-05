package methods_test

import (
	"errors"
	"testing"

	"github.com/dreygur/bkashgo/v2/common"
	"github.com/dreygur/bkashgo/v2/internal/mockgateway"
	"github.com/dreygur/bkashgo/v2/models"
)

const tokenReply = `{"id_token":"id-1","refresh_token":"refresh-1","expires_in":3600,"token_type":"Bearer","statusCode":"0000","statusMessage":"Successful"}`

func TestGetToken(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(tokenReply))

	token, err := newBkash().GetToken()
	if err != nil {
		t.Fatal(err)
	}

	rec := gw.Last()
	mockgateway.AssertEndpoint(t, rec, sandboxHost, gatewayPath+"/token/grant")
	if rec.Header.Get("username") != testUsername || rec.Header.Get("password") != testPassword {
		t.Errorf("credential headers not sent")
	}
	mockgateway.AssertBody(t, rec, map[string]string{"app_key": testAppKey, "app_secret": testAppSecret})

	if token.IdToken != "id-1" || token.RefreshToken != "refresh-1" || token.ExpiresIn != 3600 {
		t.Errorf("token decoded as %+v", token)
	}
}

func TestGetTokenLiveStore(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(tokenReply))

	bkash := newBkash()
	bkash.IsLiveStore = true
	if _, err := bkash.GetToken(); err != nil {
		t.Fatal(err)
	}

	mockgateway.AssertEndpoint(t, gw.Last(), liveHost, gatewayPath+"/token/grant")
}

func TestGetTokenMissingSecret(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(tokenReply))

	bkash := newBkash()
	bkash.AppSecret = ""
	_, err := bkash.GetToken()

	if !errors.Is(err, common.ErrEmptyRequiredField) {
		t.Errorf("err = %v, want ErrEmptyRequiredField", err)
	}
	if calls := gw.Last().Calls; calls != 0 {
		t.Errorf("calls = %d, want 0", calls)
	}
}

// Reply from the live v1.2 sandbox for bad credentials.
func TestGetTokenRejected(t *testing.T) {
	mockgateway.Start(t, mockgateway.OK(`{"statusCode":"9999","statusMessage":"Invalid or unrecognized access credentials."}`))

	token, err := newBkash().GetToken()

	var gerr *common.GatewayError
	if !errors.As(err, &gerr) || gerr.Code != "9999" {
		t.Fatalf("err = %v, want GatewayError 9999", err)
	}
	if token != nil {
		t.Errorf("token = %+v, want nil", token)
	}
}

func TestGetTokenBadReply(t *testing.T) {
	mockgateway.Start(t, mockgateway.OK(`<html>gateway down</html>`))

	if _, err := newBkash().GetToken(); err == nil {
		t.Error("want error for non JSON reply")
	}
}

func TestRefreshToken(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(tokenReply))

	token, err := newBkash().RefreshToken(&models.TokenRequest{RefreshToken: "refresh-0"})
	if err != nil {
		t.Fatal(err)
	}

	rec := gw.Last()
	mockgateway.AssertEndpoint(t, rec, sandboxHost, gatewayPath+"/token/refresh")
	mockgateway.AssertBody(t, rec, map[string]string{"app_key": testAppKey, "app_secret": testAppSecret, "refresh_token": "refresh-0"})

	if token.IdToken != "id-1" {
		t.Errorf("IdToken = %q", token.IdToken)
	}
}

func TestRefreshTokenMissing(t *testing.T) {
	_, err := newBkash().RefreshToken(&models.TokenRequest{})

	if !errors.Is(err, common.ErrEmptyRequiredField) {
		t.Errorf("err = %v, want ErrEmptyRequiredField", err)
	}
}
