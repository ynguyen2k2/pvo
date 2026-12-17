package operations

import "time"

// ReceiptView is the owner-visible result of a receipt lookup.
type ReceiptView struct {
	Expires time.Time
	Outcome Outcome
}
