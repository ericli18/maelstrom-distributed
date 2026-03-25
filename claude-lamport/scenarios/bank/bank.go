package bank

import "github.com/ericli18/maelstrom-distributed/claude-lamport/clock"

// Operation represents a bank operation with a Lamport timestamp.
type Operation struct {
	Event  clock.Event
	Type   string  // "deposit" or "interest"
	Amount float64 // For deposit: dollar amount. For interest: rate (e.g., 0.10 = 10%).
}

// Account represents a bank account that processes operations in
// Lamport Clock order to ensure deterministic balance calculation.
type Account struct {
	Balance float64
}

// NewAccount creates a new bank account with a zero balance.
func NewAccount() *Account {
	panic("not implemented: NewAccount")
}

// Apply processes a list of operations in the order given.
// Operations MUST already be sorted by Lamport Clock order.
// Returns the final balance.
//
// For "deposit" operations, the amount is added to the balance.
// For "interest" operations, the balance is multiplied by (1 + rate).
func (a *Account) Apply(ops []Operation) float64 {
	panic("not implemented: Apply")
}

// SortOperations returns a new slice of operations sorted by Lamport Clock order
// using clock.HappenedBefore.
func SortOperations(ops []Operation) []Operation {
	panic("not implemented: SortOperations")
}
