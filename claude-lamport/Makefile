.PHONY: test test-clock test-bank test-race

# Run all tests (expect failures until implementation is done)
test:
	go test ./... -v

# Run only Lamport Clock unit tests
test-clock:
	go test ./clock/... -v

# Run only bank scenario tests
test-bank:
	go test ./scenarios/bank/... -v

# Run tests with race detector
test-race:
	go test ./... -v -race
