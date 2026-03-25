package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"sync"

	maelstrom "github.com/jepsen-io/maelstrom/demo/go"

	"github.com/ericli18/maelstrom-distributed/exercises/lamport/internal/clock"
	"github.com/ericli18/maelstrom-distributed/internal/maelstromtest"
)

type eventRecord struct {
	ID      string      `json:"id"`
	Payload interface{} `json:"payload"`
	Key     clock.OrderKey
}

type snapshot struct {
	NodeID          string   `json:"node_id"`
	OrderedEventIDs []string `json:"ordered_event_ids"`
	OrderHash       string   `json:"order_hash"`
	MaxCounter      uint64   `json:"max_counter"`
}

type broadcastBody struct {
	Type    string      `json:"type"`
	Message interface{} `json:"message"`
	MsgID   int         `json:"msg_id"`
}

type replicateBody struct {
	Type    string      `json:"type"`
	EventID string      `json:"event_id"`
	Payload interface{} `json:"payload"`
	Stamp   clock.Stamp `json:"stamp"`
	Origin  string      `json:"origin"`
}

type nodeState struct {
	mu     sync.Mutex
	node   *maelstrom.Node
	clock  *clock.Clock
	peers  []string
	events map[string]eventRecord
	runDir string
}

func main() {
	n := maelstrom.NewNode()
	state := &nodeState{
		node:   n,
		events: make(map[string]eventRecord),
		runDir: os.Getenv("LAMPORT_SNAPSHOT_DIR"),
	}

	n.Handle("init", func(msg maelstrom.Message) error {
		var body struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(msg.Body, &body); err != nil {
			return err
		}
		state.mu.Lock()
		state.clock = clock.New(n.ID())
		state.mu.Unlock()
		return n.Reply(msg, map[string]any{"type": "init_ok"})
	})

	n.Handle("topology", func(msg maelstrom.Message) error {
		var body struct {
			Type     string              `json:"type"`
			Topology map[string][]string `json:"topology"`
		}
		if err := json.Unmarshal(msg.Body, &body); err != nil {
			return err
		}

		state.mu.Lock()
		state.peers = append([]string(nil), body.Topology[n.ID()]...)
		state.mu.Unlock()

		return n.Reply(msg, map[string]any{"type": "topology_ok"})
	})

	n.Handle("broadcast", func(msg maelstrom.Message) error {
		var body broadcastBody
		if err := json.Unmarshal(msg.Body, &body); err != nil {
			return err
		}

		state.mu.Lock()
		stamp := state.clock.Tick()
		record := eventRecord{
			ID:      fmt.Sprintf("%s-%d", n.ID(), body.MsgID),
			Payload: body.Message,
			Key: clock.OrderKey{
				Stamp:   stamp,
				EventID: fmt.Sprintf("%s-%d", n.ID(), body.MsgID),
			},
		}
		state.events[record.ID] = record
		peers := append([]string(nil), state.peers...)
		state.mu.Unlock()

		for _, peer := range peers {
			if peer == n.ID() {
				continue
			}

			go func(peer string, record eventRecord) {
				_ = n.Send(peer, map[string]any{
					"type":     "replicate",
					"event_id": record.ID,
					"payload":  record.Payload,
					"stamp":    record.Key.Stamp,
					"origin":   record.Key.Stamp.Origin,
				})
			}(peer, record)
		}

		return n.Reply(msg, map[string]any{"type": "broadcast_ok"})
	})

	n.Handle("replicate", func(msg maelstrom.Message) error {
		var body replicateBody
		if err := json.Unmarshal(msg.Body, &body); err != nil {
			return err
		}

		state.mu.Lock()
		if state.clock != nil {
			state.clock.Observe(body.Stamp)
		}
		if _, exists := state.events[body.EventID]; !exists {
			state.events[body.EventID] = eventRecord{
				ID:      body.EventID,
				Payload: body.Payload,
				Key: clock.OrderKey{
					Stamp:   body.Stamp,
					EventID: body.EventID,
				},
			}
		}
		state.mu.Unlock()

		return nil
	})

	n.Handle("read", func(msg maelstrom.Message) error {
		state.mu.Lock()
		events := make([]eventRecord, 0, len(state.events))
		messages := make([]any, 0, len(state.events))
		for _, record := range state.events {
			events = append(events, record)
			messages = append(messages, record.Payload)
		}
		sort.SliceStable(events, func(i, j int) bool {
			return events[i].Key.Less(events[j].Key)
		})
		maxCounter := uint64(0)
		if state.clock != nil {
			maxCounter = state.clock.Now().Counter
		}
		runDir := state.runDir
		state.mu.Unlock()

		snapshot := snapshot{
			NodeID:          n.ID(),
			OrderedEventIDs: orderedIDs(events),
			OrderHash:       hashIDs(orderedIDs(events)),
			MaxCounter:      maxCounter,
		}

		if err := emitSnapshot(runDir, snapshot); err != nil {
			log.Printf("snapshot write failed: %v", err)
		}

		return n.Reply(msg, map[string]any{
			"type":     "read_ok",
			"messages": messages,
		})
	})

	if err := n.Run(); err != nil {
		log.Fatal(err)
	}
}

func orderedIDs(events []eventRecord) []string {
	ids := make([]string, 0, len(events))
	for _, event := range events {
		ids = append(ids, event.ID)
	}
	return ids
}

func hashIDs(ids []string) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%v", ids)))
	return hex.EncodeToString(sum[:])
}

func emitSnapshot(runDir string, snapshot snapshot) error {
	payload, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}

	line := maelstromtest.SnapshotPrefix + string(payload) + "\n"
	fmt.Fprint(os.Stderr, line)

	if runDir == "" {
		return nil
	}

	if err := os.MkdirAll(runDir, 0o755); err != nil {
		return err
	}

	path := filepath.Join(runDir, snapshot.NodeID+".jsonl")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString(line)
	return err
}
