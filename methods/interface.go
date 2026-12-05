// Package methods implements tokenized checkout v1.2.0-beta.
package methods

import (
	"github.com/dreygur/bkashgo/v2/checkout"
	"github.com/dreygur/bkashgo/v2/hooks"
	"github.com/dreygur/bkashgo/v2/models"
)

type Bkash struct {
	Username  string
	Password  string
	AppKey    string
	AppSecret string

	IsLiveStore bool
	debug       bool
}

// BkashTokenizedCheckoutService is kept as an alias so existing references compile.
type BkashTokenizedCheckoutService = checkout.Service

func (b *Bkash) post(uri string, payload interface{}, token *models.TokenResponse, out interface{}) error {
	status, body, err := hooks.DoRequest(&hooks.Request{
		Debug:      b.debug,
		Payload:    payload,
		Username:   token.IdToken,
		Password:   b.AppKey,
		Url:        hooks.GenerateURI(b.IsLiveStore, uri),
		Authorized: true,
	})
	if err != nil {
		return err
	}

	return hooks.Decode(status, body, out)
}
