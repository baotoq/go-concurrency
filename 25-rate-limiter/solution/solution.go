package solution

import "time"

type Limiter struct {
	bucket chan struct{}
	done   chan struct{}
}

func NewLimiter(rate int, per time.Duration) *Limiter {
	l := &Limiter{
		bucket: make(chan struct{}, rate),
		done:   make(chan struct{}),
	}
	for range rate {
		l.bucket <- struct{}{}
	}
	go func() {
		t := time.NewTicker(per / time.Duration(rate))
		defer t.Stop()
		for {
			select {
			case <-l.done:
				return
			case <-t.C:
				select {
				case l.bucket <- struct{}{}:
				default: // bucket full, drop refill
				}
			}
		}
	}()
	return l
}

func (l *Limiter) Allow() bool {
	select {
	case <-l.bucket:
		return true
	default:
		return false
	}
}

func (l *Limiter) Stop() { close(l.done) }
