package domain

import "time"

// ThrottleWindow is how long failed sign-ins count: a key's count starts again this long after its
// last failure.
const ThrottleWindow = time.Hour

// Limit is how a throttle key reacts to failed sign-ins: the first Free cost nothing, then each one
// blocks the key for First, doubling up to Max.
type Limit struct {
	Free       int
	First, Max time.Duration
}

// The limits of the two keys a failed sign-in counts against. A username gets few tries; an address
// may be shared (a LAN party behind one router), so it gets many, and only blocks spraying.
var (
	UsernameLimit = Limit{Free: 5, First: time.Second, Max: 15 * time.Minute}
	AddressLimit  = Limit{Free: 100, First: time.Second, Max: time.Hour}
)

// Block returns how long the failures-th failure in a row blocks its key: 0 while they are free.
func (l Limit) Block(failures int) time.Duration {
	if failures <= l.Free {
		return 0
	}
	d := l.First
	for range failures - l.Free - 1 {
		if d >= l.Max {
			break
		}
		d *= 2
	}
	return min(d, l.Max)
}
