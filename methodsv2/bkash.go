// Package methodsv2 implements tokenized checkout v2.
package methodsv2

import (
	"net/url"

	"github.com/dreygur/bkashgo/v2/common"
	"github.com/dreygur/bkashgo/v2/hooks"
	"github.com/dreygur/bkashgo/v2/models"
)

type Bkash struct {
	Username  string
	Password  string
	AppKey    string
	AppSecret string

	IsLiveStore bool
	// BaseURL replaces the sandbox/live gateway when set; bKash shares the v2
	// live host during onboarding rather than in public docs.
	BaseURL string
	debug   bool
}

func (b *Bkash) url(uri string) string {
	base := b.BaseURL
	if base == "" && b.IsLiveStore {
		base = common.BKASH_V2_LIVE_GATEWAY
	}
	if base == "" {
		base = common.BKASH_V2_SANDBOX_GATEWAY
	}

	u, err := url.ParseRequestURI(base)
	if err != nil {
		return base + uri
	}
	u.Path += uri

	return u.String()
}

func (b *Bkash) send(req *hooks.Request, out interface{}) error {
	status, body, err := hooks.DoRequest(req)
	if err != nil {
		return err
	}

	return hooks.Decode(status, body, out)
}

func (b *Bkash) post(uri string, payload interface{}, token *models.TokenResponse, out interface{}) error {
	return b.send(&hooks.Request{
		Debug:      b.debug,
		Payload:    payload,
		Username:   token.IdToken,
		Password:   b.AppKey,
		Url:        b.url(uri),
		Authorized: true,
	}, out)
}
