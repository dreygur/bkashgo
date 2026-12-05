package methodsv2

import (
	"fmt"

	"github.com/dreygur/bkashgo/v2/common"
	"github.com/dreygur/bkashgo/v2/hooks"
	"github.com/dreygur/bkashgo/v2/models"
	"github.com/dreygur/bkashgo/v2/utils"
)

// bKash allows two grant or refresh calls per hour per app; a third blocks
// the app for an hour. Callers should reuse the token for its lifetime.
func (b *Bkash) tokenCall(uri string, data models.TokenRequest) (*models.TokenResponse, error) {
	var reply tokenReply
	err := b.send(&hooks.Request{
		Debug:      b.debug,
		Payload:    data,
		Username:   b.Username,
		Password:   b.Password,
		Url:        b.url(uri),
		Authorized: false,
	}, &reply)
	if err != nil {
		return nil, err
	}

	expiresIn, err := reply.expiresIn()
	if err != nil {
		return nil, fmt.Errorf("decode expires_in %q: %w", reply.ExpiresIn, err)
	}

	return &models.TokenResponse{
		IdToken:       reply.IdToken,
		RefreshToken:  reply.RefreshToken,
		ExpiresIn:     expiresIn,
		TokenType:     reply.TokenType,
		StatusCode:    reply.StatusCode,
		StatusMessage: reply.StatusMsg,
	}, nil
}

// GetToken creates a access token using bkash credentials
func (b *Bkash) GetToken() (*models.TokenResponse, error) {
	if !utils.RequireNonEmpty(b.AppKey, b.AppSecret, b.Username, b.Password) {
		return nil, common.ErrEmptyRequiredField
	}

	return b.tokenCall(common.BKASH_V2_GRANT_TOKEN_URI, models.TokenRequest{
		AppKey:    b.AppKey,
		AppSecret: b.AppSecret,
	})
}

// RefreshToken refreshes the access token
func (b *Bkash) RefreshToken(token *models.TokenRequest) (*models.TokenResponse, error) {
	if !utils.RequireNonEmpty(b.AppKey, b.AppSecret, token.RefreshToken, b.Username, b.Password) {
		return nil, common.ErrEmptyRequiredField
	}

	return b.tokenCall(common.BKASH_V2_REFRESH_TOKEN_URI, models.TokenRequest{
		AppKey:       b.AppKey,
		AppSecret:    b.AppSecret,
		RefreshToken: token.RefreshToken,
	})
}
