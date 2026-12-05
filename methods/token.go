package methods

import (
	"github.com/dreygur/bkashgo/v2/common"
	"github.com/dreygur/bkashgo/v2/hooks"
	"github.com/dreygur/bkashgo/v2/models"
	"github.com/dreygur/bkashgo/v2/utils"
)

func (b *Bkash) tokenCall(uri string, data models.TokenRequest) (*models.TokenResponse, error) {
	status, body, err := hooks.DoRequest(&hooks.Request{
		Debug:      b.debug,
		Payload:    data,
		Username:   b.Username,
		Password:   b.Password,
		Url:        hooks.GenerateURI(b.IsLiveStore, uri),
		Authorized: false,
	})
	if err != nil {
		return nil, err
	}

	var resp models.TokenResponse
	if err := hooks.Decode(status, body, &resp); err != nil {
		return nil, err
	}

	return &resp, nil
}

// GetToken creates a access token using bkash credentials
func (b *Bkash) GetToken() (*models.TokenResponse, error) {
	if !utils.RequireNonEmpty(b.AppKey, b.AppSecret, b.Username, b.Password) {
		return nil, common.ErrEmptyRequiredField
	}

	return b.tokenCall(common.BKASH_GRANT_TOKEN_URI, models.TokenRequest{
		AppKey:    b.AppKey,
		AppSecret: b.AppSecret,
	})
}

// RefreshToken refreshes the access token
func (b *Bkash) RefreshToken(token *models.TokenRequest) (*models.TokenResponse, error) {
	if !utils.RequireNonEmpty(b.AppKey, b.AppSecret, token.RefreshToken, b.Username, b.Password) {
		return nil, common.ErrEmptyRequiredField
	}

	return b.tokenCall(common.BKASH_REFRESH_TOKEN_URI, models.TokenRequest{
		AppKey:       b.AppKey,
		AppSecret:    b.AppSecret,
		RefreshToken: token.RefreshToken,
	})
}
