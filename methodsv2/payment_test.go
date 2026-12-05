package methodsv2_test

import (
	"errors"
	"testing"

	"github.com/dreygur/bkashgo/v2/common"
	"github.com/dreygur/bkashgo/v2/internal/mockgateway"
	"github.com/dreygur/bkashgo/v2/models"
)

// Doc sample, URLs shortened.
const createPaymentReply = `{"paymentId":"TR0011NaM01uE1789885888970","bkashURL":"https://sandbox.payment.bkash.com/?paymentId=TR0011NaM01uE1789885888970","callbackURL":"https://callback.com","successCallbackURL":"https://callback.com?paymentID=TR0011NaM01uE1789885888970&status=success&signature=vwJk5FkL4i","amount":"2.90","intent":"sale","currency":"BDT","paymentCreateTime":"2026-09-20T12:31:28:970 GMT+0600","transactionStatus":"Initiated","merchantInvoiceNumber":"test001","signature":"vwJk5FkL4i"}`

func paymentRequest(mode string) *models.CreateRequest {
	return &models.CreateRequest{
		Mode:                    mode,
		PayerReference:          "TEST001ABC",
		AgreementID:             "AGR1",
		CallbackURL:             "https://callback.com",
		Amount:                  "2.90",
		Currency:                "BDT",
		Intent:                  "sale",
		MerchantInvoiceNumber:   "test001",
		SubMerchantName:         "Test",
		MerchantAssociationInfo: "MI05MID54RF09123456789",
	}
}

func TestCreatePayment(t *testing.T) {
	cases := []struct {
		mode string
		uri  string
		body map[string]string
	}{
		{"0011", "/payment/create", map[string]string{
			"payerReference": "TEST001ABC", "callbackURL": "https://callback.com", "amount": "2.90", "currency": "BDT",
			"intent": "sale", "merchantInvoiceNumber": "test001", "subMerchantName": "Test", "merchantAssociationInfo": "MI05MID54RF09123456789",
		}},
		{"0001", "/payment-with-agreement/create", map[string]string{
			"agreementId": "AGR1", "callbackURL": "https://callback.com", "amount": "2.90", "currency": "BDT",
			"intent": "sale", "merchantInvoiceNumber": "test001", "subMerchantName": "Test", "merchantAssociationInfo": "MI05MID54RF09123456789",
		}},
	}

	for _, c := range cases {
		t.Run(c.mode, func(t *testing.T) {
			gw := mockgateway.Start(t, mockgateway.OK(createPaymentReply))

			resp, err := newBkash().CreatePayment(paymentRequest(c.mode), mockToken())
			if err != nil {
				t.Fatal(err)
			}

			assertCall(t, gw, c.uri, c.body)
			if resp.PaymentID != "TR0011NaM01uE1789885888970" || resp.Amount != "2.90" || resp.BkashURL == "" ||
				resp.Signature != "vwJk5FkL4i" || resp.TransactionStatus != "Initiated" {
				t.Errorf("response decoded as %+v", resp)
			}
		})
	}
}

func TestCreatePaymentValidation(t *testing.T) {
	cases := map[string]struct {
		mutate func(*models.CreateRequest)
		want   error
	}{
		"agreement mode":          {func(r *models.CreateRequest) { r.Mode = "0000" }, common.ErrInvalidMode},
		"no amount":               {func(r *models.CreateRequest) { r.Amount = "" }, common.ErrEmptyRequiredField},
		"no invoice":              {func(r *models.CreateRequest) { r.MerchantInvoiceNumber = "" }, common.ErrEmptyRequiredField},
		"no intent":               {func(r *models.CreateRequest) { r.Intent = "" }, common.ErrEmptyRequiredField},
		"no payerReference, 0011": {func(r *models.CreateRequest) { r.PayerReference = "" }, common.ErrEmptyRequiredField},
		"no agreementId, 0001":    {func(r *models.CreateRequest) { r.Mode = "0001"; r.AgreementID = "" }, common.ErrEmptyRequiredField},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			gw := mockgateway.Start(t, mockgateway.OK(`{}`))

			req := paymentRequest("0011")
			c.mutate(req)
			if _, err := newBkash().CreatePayment(req, mockToken()); !errors.Is(err, c.want) {
				t.Errorf("err = %v, want %v", err, c.want)
			}
			if calls := gw.Last().Calls; calls != 0 {
				t.Errorf("calls = %d, want 0", calls)
			}
		})
	}
}

// Error sample from the v2 Create Payment doc.
func TestCreatePaymentRejected(t *testing.T) {
	mockgateway.Start(t, mockgateway.Reply{Status: 400, Body: `{"internalCode":"invalid_currency","externalCode":"2007","errorMessageEn":"Invalid currency.","errorMessageBn":null}`})

	resp, err := newBkash().CreatePayment(paymentRequest("0011"), mockToken())

	var gerr *common.GatewayError
	if !errors.As(err, &gerr) || gerr.Code != "2007" || gerr.Message != "Invalid currency." {
		t.Fatalf("err = %v, want GatewayError 2007", err)
	}
	if resp != nil {
		t.Errorf("resp = %+v, want nil", resp)
	}
}

func TestExecutePayment(t *testing.T) {
	cases := []struct {
		name string
		req  models.ExecuteRequest
		uri  string
		body map[string]string
	}{
		{"without agreement", models.ExecuteRequest{PaymentID: "TR0011ETVFfrZ1789885992067"}, "/payment/execute",
			map[string]string{"paymentId": "TR0011ETVFfrZ1789885992067"}},
		{"with agreement", models.ExecuteRequest{PaymentID: "TR0011ETVFfrZ1789885992067", AgreementID: "AGR1"}, "/payment-with-agreement/execute",
			map[string]string{"paymentId": "TR0011ETVFfrZ1789885992067", "agreementId": "AGR1"}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			gw := mockgateway.Start(t, mockgateway.OK(`{"paymentId":"TR0011ETVFfrZ1789885992067","trxId":"DIK20PG0H4","transactionStatus":"Completed","amount":"2.90","currency":"BDT","intent":"sale","paymentExecuteTime":"2026-09-20T12:34:11:929 GMT+0600","merchantInvoiceNumber":"test001","subMerchantName":"Test","payerType":"Customer","payerReference":"TEST001ABC","payerAccount":"01770618575","maxRefundableAmount":"2.90"}`))

			req := c.req
			resp, err := newBkash().ExecutePayment(&req, mockToken())
			if err != nil {
				t.Fatal(err)
			}

			assertCall(t, gw, c.uri, c.body)
			if resp.TrxID != "DIK20PG0H4" || resp.TransactionStatus != "Completed" || resp.PayerAccount != "01770618575" || resp.MaxRefundableAmount != "2.90" {
				t.Errorf("response decoded as %+v", resp)
			}
		})
	}
}

func TestExecutePaymentTimeout(t *testing.T) {
	const (
		executePath = gatewayPath + "/payment/execute"
		queryPath   = gatewayPath + "/query/payment"
	)
	cases := []struct {
		name    string
		query   string
		wantErr error
		wantTrx string
	}{
		{"completed", `{"paymentId":"PAY2","trxId":"TRX1","transactionStatus":"Completed","merchantInvoice":"Inv1"}`, nil, "TRX1"},
		{"authorized", `{"paymentId":"PAY2","trxId":"TRX2","transactionStatus":"Authorized","intent":"authorization"}`, nil, "TRX2"},
		{"initiated", `{"paymentId":"PAY2","transactionStatus":"Initiated","verificationStatus":"Incomplete"}`, common.ErrTimeout, ""},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			gw := mockgateway.StartRoutes(t, map[string]mockgateway.Reply{
				executePath: {Timeout: true},
				queryPath:   mockgateway.OK(c.query),
			}, mockgateway.Reply{Status: 404})

			resp, err := newBkash().ExecutePayment(&models.ExecuteRequest{PaymentID: "PAY2"}, mockToken())

			if !errors.Is(err, c.wantErr) {
				t.Fatalf("err = %v, want %v", err, c.wantErr)
			}
			rec := gw.Last()
			if rec.Calls != 2 || rec.Path != queryPath {
				t.Errorf("calls = %d, last path %q; want execute then query", rec.Calls, rec.Path)
			}
			mockgateway.AssertBody(t, rec, map[string]string{"paymentId": "PAY2"})
			if c.wantErr == nil && resp.TrxID != c.wantTrx {
				t.Errorf("TrxID = %q, want %q", resp.TrxID, c.wantTrx)
			}
		})
	}
}

// Shape recorded from the live v2 sandbox.
func TestQueryPayment(t *testing.T) {
	gw := mockgateway.Start(t, mockgateway.OK(`{"paymentId":"TR0011sYu39Ki1796418774367","verificationStatus":"Incomplete","payerReference":"01770618575","paymentCreateTime":"2026-12-05T03:12:54:367 GMT+0600","amount":"1.00","currency":"BDT","intent":"sale","merchantInvoice":"probe-v2-1","transactionStatus":"Initiated","maxRefundableAmount":"1.00"}`))

	resp, err := newBkash().QueryPayment(&models.ExecuteRequest{PaymentID: "TR0011sYu39Ki1796418774367", AgreementID: "not sent"}, mockToken())
	if err != nil {
		t.Fatal(err)
	}

	assertCall(t, gw, "/query/payment", map[string]string{"paymentId": "TR0011sYu39Ki1796418774367"})
	if resp.TransactionStatus != "Initiated" || resp.UserVerificationStatus != "Incomplete" ||
		resp.MerchantInvoiceNumber != "probe-v2-1" || resp.Amount != "1.00" {
		t.Errorf("response decoded as %+v", resp)
	}
}

func TestCaptureVoid(t *testing.T) {
	type call func(*models.ExecuteRequest, *models.TokenResponse) (*models.CaptureResponse, error)
	cases := []struct {
		name   string
		call   call
		req    models.ExecuteRequest
		uri    string
		body   map[string]string
		reply  string
		status string
	}{
		{"capture", newBkash().Capture, models.ExecuteRequest{PaymentID: "TR0011lA9pldq1789893033675"}, "/payment/capture",
			map[string]string{"paymentId": "TR0011lA9pldq1789893033675"},
			`{"paymentId":"TR0011lA9pldq1789893033675","createTime":"2026-09-20T14:30:33:675 GMT+0600","updateTime":"2026-09-20T14:33:13:190 GMT+0600","trxId":"DIK90PG0SF","transactionStatus":"Completed"}`, "Completed"},
		{"capture with agreement", newBkash().Capture, models.ExecuteRequest{PaymentID: "TR0001iCuWuC81789886819265", AgreementID: "TestnewAdmin3GNBEH71789886581110"}, "/payment-with-agreement/capture",
			map[string]string{"paymentId": "TR0001iCuWuC81789886819265", "agreementId": "TestnewAdmin3GNBEH71789886581110"},
			`{"paymentId":"TR0001iCuWuC81789886819265","agreementId":"TestnewAdmin3GNBEH71789886581110","createTime":"2026-09-20T12:46:59:265 GMT+0600","updateTime":"2026-09-20T12:52:50:652 GMT+0600","trxId":"DIK80PFZSK","transactionStatus":"Completed"}`, "Completed"},
		{"void", newBkash().Void, models.ExecuteRequest{PaymentID: "TR0011M3fgKAm1789893233536"}, "/payment/void",
			map[string]string{"paymentId": "TR0011M3fgKAm1789893233536"},
			`{"paymentId":"TR0011M3fgKAm1789893233536","createTime":"2026-09-20T14:33:53:536 GMT+0600","updateTime":"2026-09-20T14:35:30:462 GMT+0600","trxId":"DIK30PG0SJ","transactionStatus":"Cancelled"}`, "Cancelled"},
		{"void with agreement", newBkash().Void, models.ExecuteRequest{PaymentID: "TR0001wjf6T0U1789887335027", AgreementID: "TestnewAdmin3GNBEH71789886581110"}, "/payment-with-agreement/void",
			map[string]string{"paymentId": "TR0001wjf6T0U1789887335027", "agreementId": "TestnewAdmin3GNBEH71789886581110"},
			`{"paymentId":"TR0001wjf6T0U1789887335027","agreementId":"TestnewAdmin3GNBEH71789886581110","createTime":"2026-09-20T12:55:35:027 GMT+0600","updateTime":"2026-09-20T12:56:32:689 GMT+0600","trxId":"DIK90PFZT5","transactionStatus":"Cancelled"}`, "Cancelled"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			gw := mockgateway.Start(t, mockgateway.OK(c.reply))

			req := c.req
			resp, err := c.call(&req, mockToken())
			if err != nil {
				t.Fatal(err)
			}

			assertCall(t, gw, c.uri, c.body)
			if resp.TransactionStatus != c.status || resp.TrxID == "" || resp.CreateTime == "" || resp.UpdateTime == "" {
				t.Errorf("response decoded as %+v", resp)
			}
		})
	}
}

// Reply recorded from the live v2 sandbox for an unknown payment.
func TestCaptureRejected(t *testing.T) {
	mockgateway.Start(t, mockgateway.Reply{Status: 400, Body: `{"internalCode":"invalid_payment_id","externalCode":"2002","errorMessageEn":"Invalid Payment ID","errorMessageBn":null}`})

	_, err := newBkash().Capture(&models.ExecuteRequest{PaymentID: "TR0000BOGUS"}, mockToken())

	var gerr *common.GatewayError
	if !errors.As(err, &gerr) || gerr.Code != "2002" {
		t.Errorf("err = %v, want GatewayError 2002", err)
	}
}

func TestPaymentMissingID(t *testing.T) {
	bkash := newBkash()
	token := mockToken()

	if _, err := bkash.ExecutePayment(&models.ExecuteRequest{}, token); !errors.Is(err, common.ErrEmptyRequiredField) {
		t.Errorf("ExecutePayment err = %v", err)
	}
	if _, err := bkash.QueryPayment(&models.ExecuteRequest{}, token); !errors.Is(err, common.ErrEmptyRequiredField) {
		t.Errorf("QueryPayment err = %v", err)
	}
	if _, err := bkash.Capture(&models.ExecuteRequest{}, token); !errors.Is(err, common.ErrEmptyRequiredField) {
		t.Errorf("Capture err = %v", err)
	}
	if _, err := bkash.Void(&models.ExecuteRequest{}, token); !errors.Is(err, common.ErrEmptyRequiredField) {
		t.Errorf("Void err = %v", err)
	}
}
