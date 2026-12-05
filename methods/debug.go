package methods

import "github.com/dreygur/bkashgo/v2/checkout"

// Debug
func (b *Bkash) Debug(enable bool) checkout.Service {
	b.debug = enable
	return b
}
