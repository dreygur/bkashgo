//go:build integration

package tests

import (
	"os"
	"testing"
)

// Sandbox transactions expire, so the ID to search for comes from env.
func TestSearch(t *testing.T) {
	trxID := os.Getenv(envTrxID)
	if trxID == "" {
		t.Skipf("set %s to a live sandbox transaction ID", envTrxID)
	}

	bkash := sandbox(t)
	token := sandboxToken(t, bkash)

	res, err := bkash.Search(trxID, token)
	if err != nil {
		t.Fatalf("search %s: %v", trxID, err)
	}
	if res.TrxID == "" {
		t.Errorf("search %s returned no trxID", trxID)
	}
}
