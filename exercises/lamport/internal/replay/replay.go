package replay

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"

	"github.com/ericli18/maelstrom-distributed/exercises/lamport/internal/clock"
)

type Event[T any] struct {
	Key   clock.OrderKey
	Value T
}

func Ordered[T any](events []Event[T]) []Event[T] {
	ordered := append([]Event[T](nil), events...)
	sort.SliceStable(ordered, func(i, j int) bool {
		return ordered[i].Key.Less(ordered[j].Key)
	})
	return ordered
}

func OrderIDs[T any](events []Event[T], idFn func(T) string) []string {
	ordered := Ordered(events)
	ids := make([]string, 0, len(ordered))
	for _, event := range ordered {
		ids = append(ids, idFn(event.Value))
	}
	return ids
}

func HashIDs(ids []string) string {
	sum := sha256.Sum256([]byte(strings.Join(ids, ",")))
	return hex.EncodeToString(sum[:])
}
