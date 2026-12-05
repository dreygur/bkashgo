package methods_test

import (
	"errors"
	"testing"

	"github.com/dreygur/bkashgo/v2/common"
	"github.com/dreygur/bkashgo/v2/internal/mockgateway"
)

func TestSearch(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(`{"trxID":"TRX1","amount":"12","transactionStatus":"Completed","statusCode":"0000"}`))

	resp, err := newBkash().Search("TRX1", mockToken())
	if err != nil {
		t.Fatal(err)
	}

	assertCall(t, gw, "/general/searchTransaction", map[string]string{"trxID": "TRX1"})
	if resp.TrxID != "TRX1" || resp.TransactionStatus != "Completed" {
		t.Errorf("response decoded as %+v", resp)
	}
}

func TestSearchMissingID(t *testing.T) {
	_, err := newBkash().Search("", mockToken())

	if !errors.Is(err, common.ErrEmptyRequiredField) {
		t.Errorf("err = %v, want ErrEmptyRequiredField", err)
	}
}
