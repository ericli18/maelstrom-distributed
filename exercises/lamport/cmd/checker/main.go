package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"sort"

	"github.com/ericli18/maelstrom-distributed/internal/maelstromtest"
)

func main() {
	runDir := flag.String("run-dir", "", "directory containing snapshot logs")
	flag.Parse()

	if *runDir == "" {
		log.Fatal("--run-dir is required")
	}

	snapshots, err := maelstromtest.ParseSnapshots(*runDir)
	if err != nil {
		log.Fatal(err)
	}
	if len(snapshots) == 0 {
		log.Fatal("no snapshots found")
	}

	latest := maelstromtest.LatestByNode(snapshots)
	if len(latest) < 1 {
		log.Fatal("no per-node snapshots found")
	}

	var hashes []string
	for nodeID, snapshot := range latest {
		if len(snapshot.OrderedEventIDs) > 0 && snapshot.MaxCounter == 0 {
			log.Fatalf("node %s never advanced its Lamport counter", nodeID)
		}
		hashes = append(hashes, snapshot.OrderHash)
	}

	sort.Strings(hashes)
	for i := 1; i < len(hashes); i++ {
		if hashes[i] != hashes[0] {
			log.Fatalf("replicas diverged: order hashes = %v", hashes)
		}
	}

	fmt.Fprintf(os.Stdout, "validated %d node snapshots\n", len(latest))
}
