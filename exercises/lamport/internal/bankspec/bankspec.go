package bankspec

import (
	"github.com/ericli18/maelstrom-distributed/exercises/lamport/internal/clock"
	"github.com/ericli18/maelstrom-distributed/exercises/lamport/internal/replay"
)

type OperationKind string

const (
	DepositOp  OperationKind = "deposit"
	InterestOp OperationKind = "interest"
)

type Operation struct {
	ID          string
	Kind        OperationKind
	AmountCents int64
	InterestBPS int64
}

type StampedOperation struct {
	Key clock.OrderKey
	Op  Operation
}

func CanonicalFixture() (int64, []StampedOperation) {
	return 10000, []StampedOperation{
		{
			Key: clock.OrderKey{
				Stamp:   clock.Stamp{Counter: 1, Origin: "n2"},
				EventID: "interest-1",
			},
			Op: Operation{
				ID:          "interest-1",
				Kind:        InterestOp,
				InterestBPS: 1000,
			},
		},
		{
			Key: clock.OrderKey{
				Stamp:   clock.Stamp{Counter: 1, Origin: "n1"},
				EventID: "deposit-1",
			},
			Op: Operation{
				ID:          "deposit-1",
				Kind:        DepositOp,
				AmountCents: 2000,
			},
		},
	}
}

func Replay(initialBalanceCents int64, ops []StampedOperation) int64 {
	events := make([]replay.Event[Operation], 0, len(ops))
	for _, op := range ops {
		events = append(events, replay.Event[Operation]{
			Key:   op.Key,
			Value: op.Op,
		})
	}

	balance := initialBalanceCents
	for _, event := range replay.Ordered(events) {
		switch event.Value.Kind {
		case DepositOp:
			balance += event.Value.AmountCents
		case InterestOp:
			balance += balance * event.Value.InterestBPS / 10000
		}
	}

	return balance
}
