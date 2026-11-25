package demo

import (
	"sync"
	"time"
)

type reloj struct {
	mu     sync.Mutex
	actual time.Time
}

func (r *reloj) Ahora() time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.actual = r.actual.Add(time.Second)
	return r.actual
}

func (r *reloj) fijar(t time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.actual = t
}

func (r *reloj) hoy() time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.actual
}
