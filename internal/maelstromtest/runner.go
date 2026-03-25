package maelstromtest

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const SnapshotPrefix = "LAMPORT_SNAPSHOT "

var ErrMaelstromMissing = errors.New("MAELSTROM_BIN is not set")

type Snapshot struct {
	NodeID          string   `json:"node_id"`
	OrderedEventIDs []string `json:"ordered_event_ids"`
	OrderHash       string   `json:"order_hash"`
	MaxCounter      uint64   `json:"max_counter"`
}

func BuildNodeBinary(ctx context.Context, outputPath string, pkg string) error {
	cmd := exec.CommandContext(ctx, "go", "build", "-o", outputPath, pkg)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func RunTest(ctx context.Context, maelstromBin string, args []string, env []string) error {
	if maelstromBin == "" {
		return ErrMaelstromMissing
	}

	cmd := exec.CommandContext(ctx, maelstromBin, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(), env...)
	return cmd.Run()
}

func ParseSnapshots(dir string) ([]Snapshot, error) {
	var paths []string

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		if filepath.Ext(path) == ".jsonl" || filepath.Ext(path) == ".log" {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	slices.Sort(paths)

	var snapshots []Snapshot
	for _, path := range paths {
		file, openErr := os.Open(path)
		if openErr != nil {
			return nil, openErr
		}

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			line = strings.TrimPrefix(line, SnapshotPrefix)
			if line == "" || !strings.HasPrefix(line, "{") {
				continue
			}

			var snapshot Snapshot
			if unmarshalErr := json.Unmarshal([]byte(line), &snapshot); unmarshalErr != nil {
				_ = file.Close()
				return nil, fmt.Errorf("parse snapshot in %s: %w", path, unmarshalErr)
			}
			snapshots = append(snapshots, snapshot)
		}

		if scanErr := scanner.Err(); scanErr != nil {
			_ = file.Close()
			return nil, scanErr
		}

		if closeErr := file.Close(); closeErr != nil {
			return nil, closeErr
		}
	}

	return snapshots, nil
}

func LatestByNode(snapshots []Snapshot) map[string]Snapshot {
	latest := make(map[string]Snapshot, len(snapshots))
	for _, snapshot := range snapshots {
		if snapshot.NodeID == "" {
			continue
		}
		latest[snapshot.NodeID] = snapshot
	}
	return latest
}
