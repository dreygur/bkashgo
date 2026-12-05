// Package bkashgo provides the methods for tokenized checkout
package bkashgo

import (
	"errors"

	"github.com/dreygur/bkashgo/v2/checkout"
	"github.com/dreygur/bkashgo/v2/methods"
	"github.com/dreygur/bkashgo/v2/methodsv2"
)

// Version selects the bKash tokenized checkout API.
type Version int

const (
	// V1_2 is v1.2.0-beta, the zero value, so an unset Version keeps old behavior.
	V1_2 Version = iota
	// V2 is the current API documented at developer.bka.sh.
	V2
)

var (
	ErrUnknownVersion     = errors.New("bkash: unknown api version")
	ErrBaseURLUnsupported = errors.New("bkash: BaseURL is only supported on V2")
)

// Config describes one merchant app.
type Config struct {
	Username  string
	Password  string
	AppKey    string
	AppSecret string

	IsLiveStore bool
	Version     Version
	// BaseURL overrides the V2 gateway. bKash shares the V2 live host during
	// onboarding; the default assumes tokenized.pay.bka.sh.
	BaseURL string
}

// NewBkash builds a client for cfg.Version.
func NewBkash(cfg Config) (checkout.Service, error) {
	switch cfg.Version {
	case V1_2:
		if cfg.BaseURL != "" {
			return nil, ErrBaseURLUnsupported
		}
		return &methods.Bkash{
			Username:    cfg.Username,
			Password:    cfg.Password,
			AppKey:      cfg.AppKey,
			AppSecret:   cfg.AppSecret,
			IsLiveStore: cfg.IsLiveStore,
		}, nil
	case V2:
		return &methodsv2.Bkash{
			Username:    cfg.Username,
			Password:    cfg.Password,
			AppKey:      cfg.AppKey,
			AppSecret:   cfg.AppSecret,
			IsLiveStore: cfg.IsLiveStore,
			BaseURL:     cfg.BaseURL,
		}, nil
	}

	return nil, ErrUnknownVersion
}

// Initiates a new BkashGo object
// It also publishes sets of methods for tokenized checkout v1.2.0-beta
func GetBkash(username, password, appKey, appSecret string, isLiveStore bool) checkout.Service {
	return &methods.Bkash{
		Username:  username,
		Password:  password,
		AppKey:    appKey,
		AppSecret: appSecret,

		IsLiveStore: isLiveStore,
	}
}
