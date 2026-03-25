# Lamport Clocks

A test-driven exercise for implementing [Lamport logical clocks](https://en.wikipedia.org/wiki/Lamport_timestamp) in Go. All tests are written and failing — your job is to make them pass by filling in the stub implementations.

## Project Structure

```
claude-lamport/
├── clock/
│   ├── lamport.go          <- YOU EDIT THIS (clock implementation)
│   └── lamport_test.go     <- 11 tests for clock invariants (do not edit)
├── scenarios/
│   └── bank/
│       ├── bank.go         <- YOU EDIT THIS (bank account logic)
│       └── bank_test.go    <- 7 tests for the bank scenario (do not edit)
└── Makefile
```

## What to Implement

### Part 1: `clock/lamport.go`

Every method currently calls `panic("not implemented: ...")`. Replace each panic with the correct logic. The struct fields `time` and `id` are already defined for you.

| Method | What it does |
|--------|-------------|
| `New(processID)` | Return a `LamportClock` with `time = 0` and the given ID |
| `Time()` | Return the current clock value |
| `ID()` | Return the process identifier |
| `Tick()` | Increment `time` by 1 (local event), return new time |
| `Send()` | Same as `Tick` — a send is a local event. Return the timestamp to attach to the message |
| `Receive(msgTime)` | Set `time = max(time, msgTime) + 1`, return new time |
| `HappenedBefore(a, b)` | Return `true` if `a.Clock < b.Clock`, or if clocks are equal, `a.ProcessID < b.ProcessID` |

### Part 2: `scenarios/bank/bank.go`

These depend on Part 1. The bank scenario demonstrates *why* Lamport ordering matters:

- **Without ordering**: Interest applied before a deposit gives the wrong balance ($0 * 1.10 + $100 = $100)
- **With ordering**: Deposit first, then interest gives the correct balance ($100 * 1.10 = $110)

| Function | What it does |
|----------|-------------|
| `NewAccount()` | Return an `Account` with `Balance = 0` |
| `Apply(ops)` | Loop over ops in order. For `"deposit"`, add `Amount` to balance. For `"interest"`, multiply balance by `(1 + Amount)`. Return final balance |
| `SortOperations(ops)` | Copy the slice, sort it using `clock.HappenedBefore`, return the sorted copy |

## Running Tests

All commands run from the `claude-lamport/` directory:

```bash
# Run everything (18 tests, all fail initially)
make test

# Run only the clock tests (11 tests)
make test-clock

# Run only the bank scenario tests (7 tests)
make test-bank

# Run with Go's race detector
make test-race
```

## Suggested Implementation Order

Work through these one at a time. Each step unlocks more passing tests:

1. `New`, `Time`, `ID` — passes `TestNew_InitializesAtZero`
2. `Tick` — passes `TestTick_IncrementsMonotonically`
3. `Send` — passes `TestSend_IncrementsAndReturnsTimestamp`
4. `Receive` — passes `TestReceive_*` and `TestConcurrentClocks_CausalOrdering`
5. `HappenedBefore` — passes all `TestHappenedBefore_*` and `TestMultipleProcesses_TotalOrder`
6. `SortOperations` — passes the bank sorting tests
7. `NewAccount` + `Apply` — passes all remaining bank tests

## The Bank Scenario

The tests simulate a distributed bank where multiple nodes issue deposits and interest calculations concurrently. The key insight:

| Operation order | Calculation | Result |
|----------------|-------------|--------|
| Deposit $100, then 10% interest | $100 * 1.10 | **$110** |
| 10% interest, then deposit $100 | $0 * 1.10 + $100 | **$100** |

Lamport Clocks give every operation a timestamp. Sorting by that timestamp ensures all nodes process operations in the same order and arrive at the same balance — even if they received the operations in different orders.
