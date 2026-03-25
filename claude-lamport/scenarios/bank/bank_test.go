package bank

import (
	"math"
	"testing"

	"github.com/ericli18/maelstrom-distributed/claude-lamport/clock"
)

func requireImpl(t *testing.T) {
	t.Helper()
	if r := recover(); r != nil {
		t.Fatalf("Not yet implemented: %v\n\tImplement it in the appropriate .go file", r)
	}
}

const epsilon = 0.001

func assertBalance(t *testing.T, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > epsilon {
		t.Errorf("Balance = %.2f, want %.2f", got, want)
	}
}

func deposit(t uint64, pid string, amount float64) Operation {
	return Operation{
		Event:  clock.Event{Clock: t, ProcessID: pid},
		Type:   "deposit",
		Amount: amount,
	}
}

func interest(t uint64, pid string, rate float64) Operation {
	return Operation{
		Event:  clock.Event{Clock: t, ProcessID: pid},
		Type:   "interest",
		Amount: rate,
	}
}

// TestBank_DepositThenInterest verifies the basic ordering scenario.
// Deposit $100 at t=1, then apply 10% interest at t=2.
// Correct result: $100 * 1.10 = $110.
func TestBank_DepositThenInterest(t *testing.T) {
	defer requireImpl(t)

	ops := []Operation{
		deposit(1, "a", 100),
		interest(2, "b", 0.10),
	}
	acct := NewAccount()
	bal := acct.Apply(ops)
	assertBalance(t, bal, 110.00)
}

// TestBank_ReversedInput_StillCorrect provides operations in the WRONG
// order and relies on SortOperations to fix the ordering.
// Without Lamport Clocks, you'd get: $0 * 1.10 + $100 = $100 (wrong).
// With Lamport Clocks: deposit first, then interest = $110 (correct).
func TestBank_ReversedInput_StillCorrect(t *testing.T) {
	defer requireImpl(t)

	ops := []Operation{
		interest(2, "b", 0.10), // presented first, but happened second
		deposit(1, "a", 100),   // presented second, but happened first
	}
	sorted := SortOperations(ops)
	acct := NewAccount()
	bal := acct.Apply(sorted)
	assertBalance(t, bal, 110.00)
}

// TestBank_MultipleDepositsAndInterest tests a more complex sequence.
// $100@t=1 + $50@t=2 = $150, then 10% interest@t=3 = $165, then $25@t=4 = $190.
func TestBank_MultipleDepositsAndInterest(t *testing.T) {
	defer requireImpl(t)

	ops := SortOperations([]Operation{
		deposit(4, "a", 25),
		interest(3, "c", 0.10),
		deposit(1, "a", 100),
		deposit(2, "b", 50),
	})
	acct := NewAccount()
	bal := acct.Apply(ops)
	assertBalance(t, bal, 190.00)
}

// TestBank_ConcurrentOps_TotalOrder tests that when two operations have the
// same Lamport timestamp, the process ID tiebreaker produces a deterministic
// result. Both "nodes" must compute the same balance.
func TestBank_ConcurrentOps_TotalOrder(t *testing.T) {
	defer requireImpl(t)

	// Two deposits at the same timestamp from different processes.
	// Process "a" deposits $100, process "b" deposits $50.
	// With tiebreaker: "a" < "b", so deposit $100 first, then $50.
	ops := []Operation{
		deposit(1, "b", 50),
		deposit(1, "a", 100),
		interest(2, "c", 0.10),
	}

	// Simulate two nodes sorting independently.
	sorted1 := SortOperations(ops)
	sorted2 := SortOperations(ops)

	acct1 := NewAccount()
	acct2 := NewAccount()
	bal1 := acct1.Apply(sorted1)
	bal2 := acct2.Apply(sorted2)

	if math.Abs(bal1-bal2) > epsilon {
		t.Errorf("Nodes disagree: node1=%.2f, node2=%.2f", bal1, bal2)
	}
	// ($100 + $50) * 1.10 = $165
	assertBalance(t, bal1, 165.00)
}

// TestBank_ThreeNodes_AllAgree simulates three nodes generating operations
// independently. Each node sorts by Lamport order and computes the balance.
// All three must agree.
func TestBank_ThreeNodes_AllAgree(t *testing.T) {
	defer requireImpl(t)

	// Node A: deposits at t=1, t=4
	// Node B: deposits at t=2, interest at t=5
	// Node C: deposit at t=3
	ops := []Operation{
		deposit(1, "a", 100),
		deposit(2, "b", 200),
		deposit(3, "c", 50),
		deposit(4, "a", 75),
		interest(5, "b", 0.05),
	}

	// Each node independently sorts and applies.
	var balances [3]float64
	for i := 0; i < 3; i++ {
		sorted := SortOperations(ops)
		acct := NewAccount()
		balances[i] = acct.Apply(sorted)
	}

	for i := 1; i < 3; i++ {
		if math.Abs(balances[0]-balances[i]) > epsilon {
			t.Errorf("Node %d disagrees: %.2f vs %.2f", i, balances[i], balances[0])
		}
	}

	// (100 + 200 + 50 + 75) * 1.05 = 446.25
	assertBalance(t, balances[0], 446.25)
}

// TestBank_EmptyOperations verifies that no operations yields a zero balance.
func TestBank_EmptyOperations(t *testing.T) {
	defer requireImpl(t)

	acct := NewAccount()
	bal := acct.Apply(nil)
	assertBalance(t, bal, 0.00)
}

// TestBank_InterestOnZeroBalance verifies that interest on $0 is still $0.
func TestBank_InterestOnZeroBalance(t *testing.T) {
	defer requireImpl(t)

	ops := []Operation{
		interest(1, "a", 0.10),
	}
	acct := NewAccount()
	bal := acct.Apply(ops)
	assertBalance(t, bal, 0.00)
}
