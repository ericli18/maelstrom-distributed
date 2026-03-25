GO ?= go

.PHONY: test lamport-smoke lamport-faults

test:
	$(GO) test ./...

lamport-smoke:
	./scripts/maelstrom/run-lamport.sh

lamport-faults:
	./scripts/maelstrom/run-lamport-faults.sh
