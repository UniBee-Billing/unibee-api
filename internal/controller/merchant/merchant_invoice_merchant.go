package merchant

import (
	"context"

	_interface "unibee/internal/interface/context"
	"unibee/internal/query"
	"unibee/utility"
)

// requireMerchantInvoice rejects a missing invoice and an invoice owned by
// another merchant with the same message, so the caller cannot tell them apart.
func requireMerchantInvoice(ctx context.Context, invoiceId string) {
	one := query.GetInvoiceByInvoiceId(ctx, invoiceId)
	utility.Assert(one != nil && one.MerchantId == _interface.GetMerchantId(ctx), "invoice not found")
}
