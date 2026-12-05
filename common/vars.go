// Package common provides the constants and error codes
package common

import "errors"

// Constants
const BKASH_SANDBOX_GATEWAY = "https://tokenized.sandbox.bka.sh/v1.2.0-beta/tokenized/checkout"
const BKASH_LIVE_GATEWAY = "https://tokenized.pay.bka.sh/v1.2.0-beta/tokenized/checkout"
const BKASH_GRANT_TOKEN_URI = "/token/grant"
const BKASH_REFRESH_TOKEN_URI = "/token/refresh"
const BKASH_CREATE_AGREEMENT_URI = "/create"
const BKASH_EXECUTE_AGREEMENT_URI = "/execute"
const BKASH_QUERY_AGREEMENT_URI = "/agreement/status"
const BKASH_CANCEL_AGREEMENT_URI = "/agreement/cancel"
const BKASH_CREATE_PAYMENT_URI = "/create"
const BKASH_EXECUTE_PAYMENT_URI = "/execute"
const BKASH_QUERY_PAYMENT_URI = "/payment/status"
const BKASH_SEARCH_TRXN_URI = "/general/searchTransaction"
const BKASH_REFUND_URI = "/payment/refund"
const BKASH_CAPTURE_URI = "/payment/confirm/capture"
const BKASH_VOID_URI = "/payment/confirm/void"

// v2 gateway. The live host is not publicly documented; Config.BaseURL overrides it.
const BKASH_V2_SANDBOX_GATEWAY = "https://tokenized.sandbox.bka.sh/v2/tokenized-checkout"
const BKASH_V2_LIVE_GATEWAY = "https://tokenized.pay.bka.sh/v2/tokenized-checkout"
const BKASH_V2_GRANT_TOKEN_URI = "/auth/grant-token"
const BKASH_V2_REFRESH_TOKEN_URI = "/auth/refresh-token"
const BKASH_V2_CREATE_AGREEMENT_URI = "/agreement/create"
const BKASH_V2_EXECUTE_AGREEMENT_URI = "/agreement/execute"
const BKASH_V2_QUERY_AGREEMENT_URI = "/query/agreement"
const BKASH_V2_CANCEL_AGREEMENT_URI = "/agreement/cancel"
const BKASH_V2_CREATE_PAYMENT_URI = "/payment/create"
const BKASH_V2_EXECUTE_PAYMENT_URI = "/payment/execute"
const BKASH_V2_CAPTURE_URI = "/payment/capture"
const BKASH_V2_VOID_URI = "/payment/void"
const BKASH_V2_AGREEMENT_CREATE_PAYMENT_URI = "/payment-with-agreement/create"
const BKASH_V2_AGREEMENT_EXECUTE_PAYMENT_URI = "/payment-with-agreement/execute"
const BKASH_V2_AGREEMENT_CAPTURE_URI = "/payment-with-agreement/capture"
const BKASH_V2_AGREEMENT_VOID_URI = "/payment-with-agreement/void"
const BKASH_V2_QUERY_PAYMENT_URI = "/query/payment"
const BKASH_V2_SEARCH_TRXN_URI = "/general/search-transaction"
const BKASH_V2_REFUND_URI = "/refund/payment/transaction"
const BKASH_V2_REFUND_STATUS_URI = "/refund/payment/status"

// Modes accepted by create calls
const MODE_AGREEMENT = "0000"
const MODE_PAYMENT_WITH_AGREEMENT = "0001"
const MODE_PAYMENT = "0011"

// SDK Error Codes
var ErrEmptyRequiredField = errors.New("empty required field")
var ErrTimeout = errors.New("api request timeout")
var ErrInvalidMode = errors.New("invalid mode value")
