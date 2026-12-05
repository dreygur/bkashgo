package bkashgo_test

import (
	"errors"
	"testing"

	"github.com/dreygur/bkashgo/v2"
	"github.com/dreygur/bkashgo/v2/internal/mockgateway"
)

const tokenReply = `{"statusCode":"0000","id_token":"id-1","refresh_token":"refresh-1","expires_in":3600}`

func config(v bkashgo.Version) bkashgo.Config {
	return bkashgo.Config{Username: "u", Password: "p", AppKey: "k", AppSecret: "s", Version: v}
}

func TestNewBkashVersions(t *testing.T) {
	cases := []struct {
		name     string
		cfg      bkashgo.Config
		wantHost string
		wantPath string
	}{
		{"zero value is v1.2", bkashgo.Config{Username: "u", Password: "p", AppKey: "k", AppSecret: "s"}, "tokenized.sandbox.bka.sh", "/v1.2.0-beta/tokenized/checkout/token/grant"},
		{"v1.2 live", func() bkashgo.Config { c := config(bkashgo.V1_2); c.IsLiveStore = true; return c }(), "tokenized.pay.bka.sh", "/v1.2.0-beta/tokenized/checkout/token/grant"},
		{"v2 sandbox", config(bkashgo.V2), "tokenized.sandbox.bka.sh", "/v2/tokenized-checkout/auth/grant-token"},
		{"v2 live", func() bkashgo.Config { c := config(bkashgo.V2); c.IsLiveStore = true; return c }(), "tokenized.pay.bka.sh", "/v2/tokenized-checkout/auth/grant-token"},
		{"v2 base url", func() bkashgo.Config {
			c := config(bkashgo.V2)
			c.BaseURL = "https://onboarding.example/v2/tc"
			return c
		}(), "onboarding.example", "/v2/tc/auth/grant-token"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			gw := mockgateway.Start(t, mockgateway.OK(tokenReply))

			svc, err := bkashgo.NewBkash(c.cfg)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := svc.GetToken(); err != nil {
				t.Fatal(err)
			}

			mockgateway.AssertEndpoint(t, gw.Last(), c.wantHost, c.wantPath)
		})
	}
}

func TestNewBkashUnknownVersion(t *testing.T) {
	svc, err := bkashgo.NewBkash(config(bkashgo.Version(99)))

	if !errors.Is(err, bkashgo.ErrUnknownVersion) {
		t.Errorf("err = %v, want ErrUnknownVersion", err)
	}
	if svc != nil {
		t.Errorf("svc = %v, want nil", svc)
	}
}

// BaseURL is for the undocumented v2 live host; v1.2 hosts are public.
func TestNewBkashBaseURLV1(t *testing.T) {
	cfg := config(bkashgo.V1_2)
	cfg.BaseURL = "https://onboarding.example"

	if _, err := bkashgo.NewBkash(cfg); !errors.Is(err, bkashgo.ErrBaseURLUnsupported) {
		t.Errorf("err = %v, want ErrBaseURLUnsupported", err)
	}
}

func TestGetBkashStaysV1(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(tokenReply))

	if _, err := bkashgo.GetBkash("u", "p", "k", "s", false).GetToken(); err != nil {
		t.Fatal(err)
	}

	mockgateway.AssertEndpoint(t, gw.Last(), "tokenized.sandbox.bka.sh", "/v1.2.0-beta/tokenized/checkout/token/grant")
}
