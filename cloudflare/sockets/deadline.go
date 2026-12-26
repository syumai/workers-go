package sockets

import (
	"sync"
	"time"
)

// A pending operation and later callers observe the same channel until the
// deadline expires. Extending or clearing it replaces only the timer.
type deadline struct {
	mu    sync.Mutex
	at    time.Time
	timer *time.Timer
	done  chan struct{}
}

func (d *deadline) set(at time.Time) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.timer != nil && !d.timer.Stop() {
		// The old callback has started. Wait until it closes its channel.
		<-d.done
	}
	d.timer = nil
	d.at = at
	select {
	case <-d.done:
		d.done = nil
	default:
	}
	if d.done == nil {
		d.done = make(chan struct{})
	}
	if at.IsZero() {
		return
	}
	ch := d.done
	if duration := time.Until(at); duration > 0 {
		d.timer = time.AfterFunc(duration, func() { close(ch) })
	} else {
		close(ch)
	}
}

func (d *deadline) wait() <-chan struct{} {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.done == nil {
		d.done = make(chan struct{})
	}
	return d.done
}

func (d *deadline) value() time.Time {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.at
}
