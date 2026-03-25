//go:build ignore

package clock

import "sync"

type LamportClock struct {
	mu   sync.Mutex
	time uint64
	id   string
}

func New(processID string) *LamportClock {
	panic("not implemented")
}

func (c *LamportClock) Time() uint64 {
	panic("not implemented")
}

func (c *LamportClock) ID() string {
	panic("not implemented")
}

func (c *LamportClock) Tick() uint64 {
	panic("not implemented")
}

func (c *LamportClock) Send() uint64 {
	panic("not implemented")
}

func (c *LamportClock) Receive(msgTime uint64) uint64 {
	panic("not implemented")
}

type Event struct {
	Clock     uint64
	ProcessID string
	Data      any
}

func HappenedBefore(a, b Event) bool {
	panic("not implemented")
}
