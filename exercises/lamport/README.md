# Lamport Clock Exercise

This directory contains the first distributed-systems exercise scaffold: Lamport clocks.

The current state is intentionally incomplete. The project compiles, but the core Lamport-clock tests fail until you implement the missing logic.

## What To Edit

Most of the exercise lives in these files:

- [internal/clock/clock.go](/home/ericli/repos/maelstrom-distributed/exercises/lamport/internal/clock/clock.go): implement the Lamport clock behavior.
- [internal/clock/clock_test.go](/home/ericli/repos/maelstrom-distributed/exercises/lamport/internal/clock/clock_test.go): unit tests for `Tick`, `Observe`, and total ordering.
- [internal/bankspec/bankspec.go](/home/ericli/repos/maelstrom-distributed/exercises/lamport/internal/bankspec/bankspec.go): deterministic replay of stamped operations.
- [internal/bankspec/bankspec_test.go](/home/ericli/repos/maelstrom-distributed/exercises/lamport/internal/bankspec/bankspec_test.go): the classic bank-ordering example.

In practice, the main file you should need to change is `internal/clock/clock.go`. The other exercise code is there to expose whether the Lamport logic is correct.

## Directory Layout

- `cmd/node`: Maelstrom node implementation used for distributed runs.
- `cmd/checker`: post-run checker for Maelstrom snapshot convergence.
- `internal/clock`: Lamport clock primitive and ordering logic.
- `internal/replay`: generic replay helpers for ordered events.
- `internal/bankspec`: deterministic business-level example showing why ordering matters.

## How To Run

From the repo root:

```bash
make test
```

Or just run the Lamport exercise tests:

```bash
go test ./exercises/lamport/...
```

If your sandbox or shell has a read-only Go cache, use writable cache paths:

```bash
env GOCACHE=/tmp/maelstrom-distributed-gocache \
  GOMODCACHE=/tmp/maelstrom-distributed-gomodcache \
  go test ./exercises/lamport/...
```

## Expected Red Tests

These tests should fail until the Lamport clock is implemented correctly:

- `TestTickAdvancesCounter`
- `TestObserveUsesMaxPlusOne`
- `TestOrderKeyUsesTieBreakers`
- `TestCanonicalFixtureAppliesDepositBeforeInterest`

The intended final behavior is:

- `Tick()` increments the local logical clock.
- `Observe(remote)` applies `max(local, remote) + 1`.
- Ordering is by `(counter, origin, event_id)` for a deterministic total order.
- The bank fixture replays `deposit` before `interest`, producing `13200` cents from an initial `10000`.

## Maelstrom Runs

Once the local logic passes, you can run the distributed scaffold from the repo root.

Smoke run:

```bash
MAELSTROM_BIN=/path/to/maelstrom make lamport-smoke
```

Fault-injected run:

```bash
MAELSTROM_BIN=/path/to/maelstrom make lamport-faults
```

These commands:

- build the node binary from `cmd/node`
- run Maelstrom's `broadcast` workload
- write Lamport snapshots per node
- validate that all nodes converge on the same event ordering hash

## Notes

- The Maelstrom node is not where you should start. It already uses the clock abstraction and is meant to become correct once the clock logic is correct.
- The bank example is a spec test, not the Maelstrom workload itself.
- Maelstrom must be installed separately; this repo only depends on the Go helper package.
