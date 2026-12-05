package methodsv2_test

import (
	"errors"
	"testing"

	"github.com/dreygur/bkashgo/v2/common"
	"github.com/dreygur/bkashgo/v2/internal/mockgateway"
	"github.com/dreygur/bkashgo/v2/models"
)

// Shape from the v2 Grant Token doc sample, token values shortened.
const tokenReply = `{"statusCode":"0000","statusMessage":"Successful","token_type":"Bearer","id_token":"id-1","refresh_token":"refresh-1","expires_in":3600}`

func TestGetToken(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(tokenReply))

	token, err := newBkash().GetToken()
	if err != nil {
		t.Fatal(err)
	}

	rec := gw.Last()
	mockgateway.AssertEndpoint(t, rec, sandboxHost, gatewayPath+"/auth/grant-token")
	if rec.Header.Get("username") != testUsername || rec.Header.Get("password") != testPassword {
		t.Errorf("credential headers not sent")
	}
	mockgateway.AssertBody(t, rec, map[string]string{"app_key": testAppKey, "app_secret": testAppSecret})

	if token.IdToken != "id-1" || token.RefreshToken != "refresh-1" || token.ExpiresIn != 3600 {
		t.Errorf("token decoded as %+v", token)
	}
}

// The v2 table types expires_in as a string; the samples send a number.
func TestGetTokenExpiresInString(t *testing.T) {
	mockgateway.Start(t, mockgateway.OK(`{"statusCode":"0000","id_token":"id-1","refresh_token":"refresh-1","expires_in":"3600"}`))

	token, err := newBkash().GetToken()
	if err != nil {
		t.Fatal(err)
	}
	if token.ExpiresIn != 3600 {
		t.Errorf("ExpiresIn = %d, want 3600", token.ExpiresIn)
	}
}

func TestGetTokenHosts(t *testing.T) {
	cases := []struct {
		name     string
		live     bool
		baseURL  string
		wantHost string
		wantPath string
	}{
		{"sandbox", false, "", sandboxHost, gatewayPath + "/auth/grant-token"},
		{"live", true, "", liveHost, gatewayPath + "/auth/grant-token"},
		{"override", true, "https://onboarding.example/v2/tc", "onboarding.example", "/v2/tc/auth/grant-token"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			gw := mockgateway.Start(t, mockgateway.OK(tokenReply))

			bkash := newBkash()
			bkash.IsLiveStore = c.live
			bkash.BaseURL = c.baseURL
			if _, err := bkash.GetToken(); err != nil {
				t.Fatal(err)
			}

			mockgateway.AssertEndpoint(t, gw.Last(), c.wantHost, c.wantPath)
		})
	}
}

// Error sample from the v2 Grant Token doc.
func TestGetTokenRejected(t *testing.T) {
	mockgateway.Start(t, mockgateway.OK(`{"statusCode":"9999","statusMessage":"Invalid or unrecognized access credentials."}`))

	_, err := newBkash().GetToken()

	var gerr *common.GatewayError
	if !errors.As(err, &gerr) || gerr.Code != "9999" {
		t.Errorf("err = %v, want GatewayError 9999", err)
	}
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

func TestRefreshToken(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(tokenReply))

	token, err := newBkash().RefreshToken(&models.TokenRequest{RefreshToken: "refresh-0"})
	if err != nil {
		t.Fatal(err)
	}

	rec := gw.Last()
	mockgateway.AssertEndpoint(t, rec, sandboxHost, gatewayPath+"/auth/refresh-token")
	mockgateway.AssertBody(t, rec, map[string]string{"app_key": testAppKey, "app_secret": testAppSecret, "refresh_token": "refresh-0"})
	if token.IdToken != "id-1" {
		t.Errorf("IdToken = %q", token.IdToken)
	}
}
