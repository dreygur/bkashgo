//go:build integration

package tests

import (
	"testing"

	"github.com/dreygur/bkashgo/v2/models"
)

func TestGetToken(t *testing.T) {
	bkash := sandbox(t)
	token := sandboxToken(t, bkash)

	if token.IdToken == "" || token.RefreshToken == "" {
		t.Fatalf("grant returned an empty token")
	}

	t.Run("test RefreshToken", func(t *testing.T) {
		refreshed, err := bkash.RefreshToken(&models.TokenRequest{
			RefreshToken: token.RefreshToken,
		})
		if err != nil {
			t.Fatal(err)
		}
		if refreshed.IdToken == "" {
			t.Error("refresh returned an empty token")
		}
	})
}
