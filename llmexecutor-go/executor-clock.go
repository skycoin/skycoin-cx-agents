package llmexecutor

import "time"

// Clock is the time of an executor, which a test replaces.
type Clock interface {
	ClockTimeRead() time.Time
	// ClockCallAfter calls call once wait has passed, on a goroutine of its own.
	// stop drops a call that has not started.
	ClockCallAfter(wait time.Duration, call func()) (stop func())
}

// clockSystem is the clock of the computer.
type clockSystem struct{}

func (clockSystem) ClockTimeRead() time.Time { return time.Now() }

func (clockSystem) ClockCallAfter(wait time.Duration, call func()) (stop func()) {
	timer := time.AfterFunc(wait, call)
	return func() { timer.Stop() }
}
