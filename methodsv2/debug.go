package methodsv2

import "github.com/dreygur/bkashgo/v2/checkout"

// Debug prints raw request and response JSON
func (b *Bkash) Debug(enable bool) checkout.Service {
	b.debug = enable
	return b
}
