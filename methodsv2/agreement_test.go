package methodsv2_test

import (
	"errors"
	"testing"

	"github.com/dreygur/bkashgo/v2/common"
	"github.com/dreygur/bkashgo/v2/internal/mockgateway"
	"github.com/dreygur/bkashgo/v2/models"
)

// Doc sample, URLs shortened.
const createAgreementReply = `{"paymentId":"TR0000U0IYi9s1789633629640","agreementId":"TestnewAdminZNEVVDS1789633629640","bkashURL":"https://sandbox.payment.bkash.com/?paymentId=TR0000U0IYi9s1789633629640","callbackURL":"https://callback.com/","successCallbackURL":"https://callback.com/?agreementId=TestnewAdminZNEVVDS1789633629640&status=success&signature=xNbJLoDibR","payerReference":"TEST442123","agreementStatus":"Initiated","agreementCreateTime":"2026-09-17T14:27:09:640 GMT+0600","signature":"xNbJLoDibR"}`

func TestCreateAgreement(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(createAgreementReply))

	resp, err := newBkash().CreateAgreement(&models.CreateRequest{
		Mode:           "0000",
		PayerReference: "TEST442123",
		CallbackURL:    "https://callback.com/",
		Intent:         "sale",
		Currency:       "BDT",
	}, mockToken())
	if err != nil {
		t.Fatal(err)
	}

	assertCall(t, gw, "/agreement/create", map[string]string{
		"payerReference": "TEST442123",
		"callbackURL":    "https://callback.com/",
	})
	if resp.PaymentID != "TR0000U0IYi9s1789633629640" || resp.AgreementID != "TestnewAdminZNEVVDS1789633629640" ||
		resp.BkashURL == "" || resp.AgreementStatus != "Initiated" || resp.Signature != "xNbJLoDibR" {
		t.Errorf("response decoded as %+v", resp)
	}
}

func TestCreateAgreementValidation(t *testing.T) {
	cases := map[string]struct {
		req  models.CreateRequest
		want error
	}{
		"payment mode":      {models.CreateRequest{Mode: "0011", PayerReference: "p", CallbackURL: "c"}, common.ErrInvalidMode},
		"no payerReference": {models.CreateRequest{Mode: "0000", CallbackURL: "c"}, common.ErrEmptyRequiredField},
		"no callbackURL":    {models.CreateRequest{Mode: "0000", PayerReference: "p"}, common.ErrEmptyRequiredField},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			gw := mockgateway.Start(t, mockgateway.OK(`{}`))

			req := c.req
			if _, err := newBkash().CreateAgreement(&req, mockToken()); !errors.Is(err, c.want) {
				t.Errorf("err = %v, want %v", err, c.want)
			}
			if calls := gw.Last().Calls; calls != 0 {
				t.Errorf("calls = %d, want 0", calls)
			}
		})
	}
}

// Error sample from the v2 Execute Agreement doc.
func TestExecuteAgreementRejected(t *testing.T) {
	mockgateway.Start(t, mockgateway.Reply{Status: 400, Body: `{"internalCode":"agreement_already_exists","externalCode":"2050","errorMessageEn":"Agreement already exists","errorMessageBn":null}`})

	_, err := newBkash().ExecuteAgreement(&models.ExecuteRequest{AgreementID: "AGR1"}, mockToken())

	var gerr *common.GatewayError
	if !errors.As(err, &gerr) || gerr.Code != "2050" || gerr.HTTPStatus != 400 {
		t.Errorf("err = %v, want GatewayError 2050 over HTTP 400", err)
	}
}

func TestExecuteAgreement(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(`{"paymentId":"TR0000Cj43YOO1789633823180","agreementId":"TestnewAdmin4GCYE4Q1789633823180","agreementStatus":"Completed","agreementExecuteTime":"2026-09-17T14:31:22:739 GMT+0600","payerReference":"TEST442123","payerAccount":"01770618575","payerType":"Customer"}`))

	resp, err := newBkash().ExecuteAgreement(&models.ExecuteRequest{PaymentID: "not sent", AgreementID: "TestnewAdmin4GCYE4Q1789633823180"}, mockToken())
	if err != nil {
		t.Fatal(err)
	}

	assertCall(t, gw, "/agreement/execute", map[string]string{"agreementId": "TestnewAdmin4GCYE4Q1789633823180"})
	if resp.AgreementStatus != "Completed" || resp.PayerAccount != "01770618575" || resp.PayerType != "Customer" {
		t.Errorf("response decoded as %+v", resp)
	}
}

func TestQueryAgreement(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(`{"paymentId":"TR0000Cj43YOO1789633823180","verificationStatus":"Complete","payerReference":"TEST442123","payerAccount":"01770618575","payerType":"Customer","agreementId":"TestnewAdmin4GCYE4Q1789633823180","agreementStatus":"Completed","agreementCreateTime":"2026-09-17T14:30:23:180 GMT+0600","agreementExecuteTime":"2026-09-17T14:31:22:739 GMT+0600"}`))

	resp, err := newBkash().QueryAgreement(&models.AgreementRequest{AgreementID: "TestnewAdmin4GCYE4Q1789633823180"}, mockToken())
	if err != nil {
		t.Fatal(err)
	}

	assertCall(t, gw, "/query/agreement", map[string]string{"agreementId": "TestnewAdmin4GCYE4Q1789633823180"})
	if resp.AgreementStatus != "Completed" || resp.VerificationStatus != "Complete" || resp.AgreementCreateTime == "" {
		t.Errorf("response decoded as %+v", resp)
	}
}

func TestCancelAgreement(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(`{"paymentId":"TR0000Cj43YOO1789633823180","agreementId":"TestnewAdmin4GCYE4Q1789633823180","payerReference":"TEST442123","agreementVoidTime":"2026-09-17T17:50:03:156 GMT+0600","agreementStatus":"Cancelled"}`))

	resp, err := newBkash().CancelAgreement(&models.CreateRequest{AgreementID: "TestnewAdmin4GCYE4Q1789633823180", Amount: "not sent"}, mockToken())
	if err != nil {
		t.Fatal(err)
	}

	assertCall(t, gw, "/agreement/cancel", map[string]string{"agreementId": "TestnewAdmin4GCYE4Q1789633823180"})
	if resp.AgreementStatus != "Cancelled" || resp.AgreementVoidTime == "" {
		t.Errorf("response decoded as %+v", resp)
	}
}

func TestAgreementMissingID(t *testing.T) {
	bkash := newBkash()
	token := mockToken()

	if _, err := bkash.ExecuteAgreement(&models.ExecuteRequest{PaymentID: "v1.2 field only"}, token); !errors.Is(err, common.ErrEmptyRequiredField) {
		t.Errorf("ExecuteAgreement err = %v", err)
	}
	if _, err := bkash.QueryAgreement(&models.AgreementRequest{}, token); !errors.Is(err, common.ErrEmptyRequiredField) {
		t.Errorf("QueryAgreement err = %v", err)
	}
	if _, err := bkash.CancelAgreement(&models.CreateRequest{}, token); !errors.Is(err, common.ErrEmptyRequiredField) {
		t.Errorf("CancelAgreement err = %v", err)
	}
}
