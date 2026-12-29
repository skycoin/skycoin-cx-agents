package llmexecutor

import (
	"sync"
	"time"
)

// clockJumping is a clock that moves only when somebody waits. A wait ends at once
// and moves the time to its end, so a test of a day takes no time.
type clockJumping struct {
	mutex sync.Mutex
	time  time.Time
	waits []time.Duration
}

func (clock *clockJumping) ClockTimeRead() time.Time {
	clock.mutex.Lock()
	defer clock.mutex.Unlock()
	return clock.time
}

func (clock *clockJumping) ClockCallAfter(wait time.Duration, call func()) (stop func()) {
	clock.mutex.Lock()
	defer clock.mutex.Unlock()
	clock.time = clock.time.Add(wait)
	clock.waits = append(clock.waits, wait)
	go call()
	return func() {}
}
