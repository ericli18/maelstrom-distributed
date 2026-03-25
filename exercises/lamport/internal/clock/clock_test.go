package clock

import "testing"

func TestTickAdvancesCounter(t *testing.T) {
	clock := New("n1")

	first := clock.Tick()
	second := clock.Tick()

	if first.Counter != 1 {
		t.Fatalf("first tick = %d, want 1", first.Counter)
	}
	if second.Counter != 2 {
		t.Fatalf("second tick = %d, want 2", second.Counter)
	}
}

func TestObserveUsesMaxPlusOne(t *testing.T) {
	clock := New("n2")
	clock.Tick()

	got := clock.Observe(Stamp{Counter: 4, Origin: "n1"})
	if got.Counter != 5 {
		t.Fatalf("observe counter = %d, want 5", got.Counter)
	}
}

func TestOrderKeyUsesTieBreakers(t *testing.T) {
	a := OrderKey{
		Stamp:   Stamp{Counter: 1, Origin: "n1"},
		EventID: "deposit",
	}
	b := OrderKey{
		Stamp:   Stamp{Counter: 1, Origin: "n2"},
		EventID: "interest",
	}

	if !a.Less(b) {
		t.Fatalf("expected %v to sort before %v", a, b)
	}
}
