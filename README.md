# bKashGo

This go SDK aim to implement bKash tokenized api

[![Go Reference](https://pkg.go.dev/badge/github.com/dreygur/bkashgo/v2.svg)](https://pkg.go.dev/github.com/dreygur/bkashgo/v2) [![CodeQL](https://github.com/dreygur/bkashgo/actions/workflows/codeql-analysis.yml/badge.svg)](https://github.com/dreygur/bkashgo/actions/workflows/codeql-analysis.yml)

Ref:

- [Integration Guide](https://developer.bka.sh/docs/tokenized-checkout-process)
- [Specification/Reference](https://developer.bka.sh/reference)

## Feautures

### Tokenized Checkout

- Grant Token
- Refresh Token
- Create Agreement
- Execute Agreement
- Query Agreement
- Cancel Agreement
- Create Payment
- Execute Payment
- Query Payment
- Search Transaction
- Refund Transaction
- Refund Status
- Capture and Void (intent `authorization`)
- Callback signature check

Both bKash APIs are supported: v1.2.0-beta (the default) and v2.

## Install

```sh
go get github.com/dreygur/bkashgo/v2
```

## Examples:

**To Generate a Token**

```go
// bKash Instance
bkash := bkashgo.GetBkash(username, password, appKey, appSecret, isLiveStore)

// Token and error message
token, err := bkash.GetToken()
if err != nil {
  panic(err)
}
fmt.Println(token)
```

**To Generate Refresh Token**

```go
// bKash Instance
bkash := bkashgo.GetBkash(username, password, appKey, appSecret, isLiveStore)

// Token and error message
token, err := bkash.GetToken()
if err != nil {
  panic(err)
}

refreshToken, err := bkash.RefreshToken(&models.TokenRequest{
  RefreshToken: token.RefreshToken
})
if err != nil {
  panic(err)
}
fmt.Println(refreshToken)
```

If you wish to debug the JSON Request and Response

```go
bkash := bkashgo.GetBkash(username, password, appKey, appSecret, isLiveStore).Debug(true)
```

**To use the v2 API**

```go
bkash, err := bkashgo.NewBkash(bkashgo.Config{
  Username:  username,
  Password:  password,
  AppKey:    appKey,
  AppSecret: appSecret,
  Version:   bkashgo.V2,
})
if err != nil {
  panic(err)
}
```

The methods are the same for both versions. Differences that matter to callers:

- v2 allows two grant or refresh token calls per hour per app; a third blocks the app for an hour. Reuse the token until it expires.
- `ExecuteAgreement` reads `PaymentID` on v1.2 and `AgreementID` on v2.
- On v2, set `AgreementID` on `ExecuteRequest` for a payment made with an agreement; it picks the matching execute, capture and void endpoints.
- v2 `Refund` requires `Amount`, `SKU` and `Reason`.
- bKash does not publish the v2 live host. The default is `tokenized.pay.bka.sh/v2/tokenized-checkout`; set `Config.BaseURL` if your onboarding sheet says otherwise.

**Errors**

When bKash reports a failure, the response is nil and the error is a `*common.GatewayError`:

```go
resp, err := bkash.ExecutePayment(&models.ExecuteRequest{PaymentID: paymentID}, token)
var gerr *common.GatewayError
if errors.As(err, &gerr) {
  fmt.Println(gerr.Code, gerr.Message) // e.g. 2056 Invalid Payment State
}
```

A timed out execute is resolved with Query Payment, as bKash requires. If the payment is not settled, the error is `common.ErrTimeout`.

**Callbacks**

```go
cb := callback.Parse(r.URL.Query())
if !cb.Verify(storedSignature) { // Signature from the create response
  http.Error(w, "unknown payment", http.StatusBadRequest)
  return
}
```

The signature only ties the callback to a payment you created. `Status` comes from the URL, so execute or query the payment before fulfilling the order.

## Upgrading from v1

- Import `github.com/dreygur/bkashgo/v2`.
- Gateway failures now return `*common.GatewayError` with a nil response. Code that ignored `err` and read `resp.StatusCode` will panic on a nil pointer; check `err` first.
- `Debug` returns `checkout.Service` instead of `*methods.Bkash`.
- `checkout.Service` (alias `methods.BkashTokenizedCheckoutService`) gained `Capture`, `Void` and `RefundStatus`; your own implementations or mocks need them.
- v1.2 `Refund` requires `Amount`. Use `RefundStatus` to check a refund.
- `hooks.DoRequest` also returns the HTTP status.

Made with ❤️ by [Rakibul Yeasin](https://facebook.com/dreygur)
