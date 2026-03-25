package bankspec

import "testing"

func TestCanonicalFixtureAppliesDepositBeforeInterest(t *testing.T) {
	initialBalance, fixture := CanonicalFixture()

	got := Replay(initialBalance, fixture)
	const want = int64(13200)

	if got != want {
		t.Fatalf("balance = %d, want %d", got, want)
	}
}
