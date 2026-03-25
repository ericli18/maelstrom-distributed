package clock

import (
	"fmt"
	"sort"
	"testing"
)

// requireImpl catches panics from unimplemented stubs and converts them
// to clear test failures pointing the user to the right file.
func requireImpl(t *testing.T) {
	t.Helper()
	if r := recover(); r != nil {
		t.Fatalf("Not yet implemented: %v\n\tImplement it in clock/lamport.go", r)
	}
}

func TestNew_InitializesAtZero(t *testing.T) {
	defer requireImpl(t)

	c := New("p1")
	if c.Time() != 0 {
		t.Errorf("New clock should start at 0, got %d", c.Time())
	}
	if c.ID() != "p1" {
		t.Errorf("ID should be 'p1', got %q", c.ID())
	}
}

func TestTick_IncrementsMonotonically(t *testing.T) {
	defer requireImpl(t)

	c := New("p1")
	for i := uint64(1); i <= 3; i++ {
		got := c.Tick()
		if got != i {
			t.Errorf("Tick #%d: expected %d, got %d", i, i, got)
		}
		if c.Time() != i {
			t.Errorf("Time after tick #%d: expected %d, got %d", i, i, c.Time())
		}
	}
}

func TestSend_IncrementsAndReturnsTimestamp(t *testing.T) {
	defer requireImpl(t)

	c := New("p1")
	c.Tick() // time = 1

	ts := c.Send()
	if ts != 2 {
		t.Errorf("Send should return 2, got %d", ts)
	}
	if c.Time() != 2 {
		t.Errorf("Time after Send should be 2, got %d", c.Time())
	}
}

func TestReceive_TakesMaxPlusOne(t *testing.T) {
	defer requireImpl(t)

	c := New("p1")
	// Advance to time 5
	for i := 0; i < 5; i++ {
		c.Tick()
	}

	// Receive a message with timestamp 3 (less than local).
	// New time = max(5, 3) + 1 = 6
	got := c.Receive(3)
	if got != 6 {
		t.Errorf("Receive(3) at time 5: expected 6, got %d", got)
	}

	// Receive a message with timestamp 10 (greater than local).
	// New time = max(6, 10) + 1 = 11
	got = c.Receive(10)
	if got != 11 {
		t.Errorf("Receive(10) at time 6: expected 11, got %d", got)
	}
}

func TestReceive_WhenRemoteIsZero(t *testing.T) {
	defer requireImpl(t)

	c := New("p1")
	for i := 0; i < 5; i++ {
		c.Tick()
	}

	got := c.Receive(0)
	if got != 6 {
		t.Errorf("Receive(0) at time 5: expected 6, got %d", got)
	}
}

func TestConcurrentClocks_CausalOrdering(t *testing.T) {
	defer requireImpl(t)

	p1 := New("p1")
	p2 := New("p2")

	// P1 does three local events, then sends.
	p1.Tick() // 1
	p1.Tick() // 2
	p1.Tick() // 3
	sendTS := p1.Send() // 4

	if sendTS != 4 {
		t.Errorf("P1 send timestamp: expected 4, got %d", sendTS)
	}

	// P2 has done one local event, then receives P1's message.
	p2.Tick() // 1
	recvTS := p2.Receive(sendTS) // max(1, 4) + 1 = 5

	if recvTS != 5 {
		t.Errorf("P2 receive timestamp: expected 5, got %d", recvTS)
	}

	// P2's clock is now ahead of P1's, reflecting causal knowledge.
	if p2.Time() <= p1.Time() {
		t.Errorf("After receiving, P2 (%d) should be ahead of P1 (%d)", p2.Time(), p1.Time())
	}
}

func TestHappenedBefore_DifferentTimestamps(t *testing.T) {
	defer requireImpl(t)

	a := Event{Clock: 3, ProcessID: "p1"}
	b := Event{Clock: 5, ProcessID: "p2"}

	if !HappenedBefore(a, b) {
		t.Error("Event at t=3 should happen before event at t=5")
	}
	if HappenedBefore(b, a) {
		t.Error("Event at t=5 should NOT happen before event at t=3")
	}
}

func TestHappenedBefore_SameTimestamp_BreaksByID(t *testing.T) {
	defer requireImpl(t)

	a := Event{Clock: 5, ProcessID: "p1"}
	b := Event{Clock: 5, ProcessID: "p2"}

	if !HappenedBefore(a, b) {
		t.Error("At same timestamp, 'p1' should come before 'p2' (lexicographic)")
	}
	if HappenedBefore(b, a) {
		t.Error("At same timestamp, 'p2' should NOT come before 'p1'")
	}
}

func TestHappenedBefore_Irreflexive(t *testing.T) {
	defer requireImpl(t)

	a := Event{Clock: 5, ProcessID: "p1"}
	if HappenedBefore(a, a) {
		t.Error("An event should NOT happen before itself")
	}
}

func TestHappenedBefore_Transitive(t *testing.T) {
	defer requireImpl(t)

	a := Event{Clock: 1, ProcessID: "p1"}
	b := Event{Clock: 2, ProcessID: "p2"}
	c := Event{Clock: 3, ProcessID: "p3"}

	if !HappenedBefore(a, b) {
		t.Fatal("a should happen before b")
	}
	if !HappenedBefore(b, c) {
		t.Fatal("b should happen before c")
	}
	if !HappenedBefore(a, c) {
		t.Error("Transitivity violated: a < b and b < c, but NOT a < c")
	}
}

func TestMultipleProcesses_TotalOrder(t *testing.T) {
	defer requireImpl(t)

	// Three clocks each produce events.
	clocks := []*LamportClock{New("p1"), New("p2"), New("p3")}
	var events []Event
	for _, c := range clocks {
		for j := 0; j < 3; j++ {
			ts := c.Tick()
			events = append(events, Event{
				Clock:     ts,
				ProcessID: c.ID(),
				Data:      fmt.Sprintf("%s-event-%d", c.ID(), j),
			})
		}
	}

	// Sort using HappenedBefore.
	sort.Slice(events, func(i, j int) bool {
		return HappenedBefore(events[i], events[j])
	})

	// Verify the sort is a valid total order: no two adjacent elements are equal
	// and the order is deterministic (sort again, get same result).
	sorted1 := make([]Event, len(events))
	copy(sorted1, events)

	sort.Slice(events, func(i, j int) bool {
		return HappenedBefore(events[i], events[j])
	})

	for i := range events {
		if events[i].Clock != sorted1[i].Clock || events[i].ProcessID != sorted1[i].ProcessID {
			t.Fatalf("Sort is not deterministic at index %d", i)
		}
	}

	// Verify monotonicity: each event's clock >= previous event's clock.
	for i := 1; i < len(events); i++ {
		if events[i].Clock < events[i-1].Clock {
			t.Errorf("Non-monotonic at index %d: %d < %d",
				i, events[i].Clock, events[i-1].Clock)
		}
	}
}
