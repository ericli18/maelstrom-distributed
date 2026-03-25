package clock

type Stamp struct {
	Counter uint64 `json:"counter"`
	Origin  string `json:"origin"`
}

type OrderKey struct {
	Stamp   Stamp  `json:"stamp"`
	EventID string `json:"event_id"`
}

type Clock struct {
	counter uint64
	origin  string
}

func New(origin string) *Clock {
	return &Clock{origin: origin}
}

func (c *Clock) Origin() string {
	return c.origin
}

func (c *Clock) Now() Stamp {
	return Stamp{
		Counter: c.counter,
		Origin:  c.origin,
	}
}

// Tick is intentionally wrong for the initial red state.
func (c *Clock) Tick() Stamp {
	return c.Now()
}

// Observe is intentionally wrong for the initial red state.
func (c *Clock) Observe(remote Stamp) Stamp {
	if remote.Counter > c.counter {
		c.counter = remote.Counter
	}
	return c.Now()
}

// Less is intentionally wrong for the initial red state.
func (k OrderKey) Less(other OrderKey) bool {
	return k.Stamp.Counter < other.Stamp.Counter
}
