package callback_test

import (
	"net/url"
	"testing"

	"github.com/dreygur/bkashgo/v2/callback"
)

func query(t *testing.T, raw string) url.Values {
	t.Helper()

	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u.Query()
}

// URLs from the v2 Create Payment and Create Agreement doc samples.
func TestParse(t *testing.T) {
	cases := []struct {
		raw  string
		want callback.Callback
	}{
		{"https://callback.com?paymentID=TR0011NaM01uE1789885888970&status=success&signature=vwJk5FkL4i",
			callback.Callback{PaymentID: "TR0011NaM01uE1789885888970", Status: callback.StatusSuccess, Signature: "vwJk5FkL4i"}},
		{"https://callback.com?paymentID=TR0011NaM01uE1789885888970&status=cancel&signature=vwJk5FkL4i",
			callback.Callback{PaymentID: "TR0011NaM01uE1789885888970", Status: callback.StatusCancel, Signature: "vwJk5FkL4i"}},
		{"https://callback.com/?agreementId=TestnewAdminZNEVVDS1789633629640&status=failure&signature=xNbJLoDibR",
			callback.Callback{AgreementID: "TestnewAdminZNEVVDS1789633629640", Status: callback.StatusFailure, Signature: "xNbJLoDibR"}},
		{"https://callbak.com?paymentID=TR0001Q7jy30T1789634251086&status=success&signature=QZ3iywPmcc&agreementId=AGR1",
			callback.Callback{PaymentID: "TR0001Q7jy30T1789634251086", AgreementID: "AGR1", Status: callback.StatusSuccess, Signature: "QZ3iywPmcc"}},
		{"https://merchant.example/cb?paymentID=TR0011ON1565154754797&status=success",
			callback.Callback{PaymentID: "TR0011ON1565154754797", Status: callback.StatusSuccess}},
	}

	for _, c := range cases {
		if got := callback.Parse(query(t, c.raw)); got != c.want {
			t.Errorf("Parse(%q) = %+v, want %+v", c.raw, got, c.want)
		}
	}
}

func TestVerify(t *testing.T) {
	cases := []struct {
		name      string
		signature string
		expected  string
		want      bool
	}{
		{"match", "vwJk5FkL4i", "vwJk5FkL4i", true},
		{"mismatch", "vwJk5FkL4i", "QZ3iywPmcc", false},
		{"case differs", "vwjk5fkl4i", "vwJk5FkL4i", false},
		{"callback without signature", "", "vwJk5FkL4i", false},
		{"nothing stored", "vwJk5FkL4i", "", false},
		{"both empty", "", "", false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cb := callback.Callback{PaymentID: "PAY", Status: callback.StatusSuccess, Signature: c.signature}
			if got := cb.Verify(c.expected); got != c.want {
				t.Errorf("Verify(%q) = %v, want %v", c.expected, got, c.want)
			}
		})
	}
}
