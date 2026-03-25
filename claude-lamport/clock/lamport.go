package clock

import "sync"

type LamportClock struct {
	mu   sync.Mutex
	time uint64
	id   string
}

func New(processID string) *LamportClock {
	return &LamportClock{
		time: 0,
		id:   processID,
	}
}

func (c *LamportClock) Time() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.time
}

func (c *LamportClock) ID() string {
	return c.id
}

func (c *LamportClock) Tick() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.time += 1
	return c.time
}

func (c *LamportClock) Send() uint64 {
	return c.Tick()
}

func (c *LamportClock) Receive(msgTime uint64) uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.time = max(c.time, msgTime) + 1
	return c.time
}

type Event struct {
	Clock     uint64
	ProcessID string
	Data      any
}

func HappenedBefore(a, b Event) bool {
	if a.Clock < b.Clock {
		return true
	} else if a.Clock > b.Clock {
		return false
	}

	return a.ProcessID < b.ProcessID
}
