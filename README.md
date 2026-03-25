# maelstrom-distributed

Lamport clock scaffolding built around Go and Maelstrom.

## Targets

- `make test`: run the red unit/spec tests.
- `make lamport-smoke`: build the Lamport node, run a Maelstrom smoke test, then run the custom checker.
- `make lamport-faults`: same as smoke, but with harsher network settings.

## Environment

The local toolchain already has Go, Java, Graphviz, and gnuplot. Maelstrom itself is not vendored here; set `MAELSTROM_BIN` to the Maelstrom executable before running the integration targets.
