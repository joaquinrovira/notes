package sizedpool

import "sync"

type Pool[T any] struct {
	sem  chan struct{}
	pool sync.Pool
}

func New[T any](sz uint64, fn func() T) *Pool[T] {
	if sz == 0 {
		panic("invalid pool size: must be greater than 0")
	}
	return &Pool[T]{
		sem:  make(chan struct{}, sz),
		pool: sync.Pool{New: func() any { return fn() }},
	}
}

type Lease[T any] struct {
	Value   T
	release func()
}

func (l Lease[T]) Release() {
	if l.release != nil {
		l.release()
	}
}
func (p *Pool[T]) newLease(v T) Lease[T] {
	return Lease[T]{
		Value: v,
		release: sync.OnceFunc(func() {
			p.pool.Put(v)
			<-p.sem
		}),
	}
}

func (p *Pool[T]) Get() Lease[T] {
	p.sem <- struct{}{}
	return p.newLease(p.pool.Get().(T))
}

func (p *Pool[T]) TryGet() (Lease[T], bool) {
	select {
	case p.sem <- struct{}{}:
		return p.newLease(p.pool.Get().(T)), true
	default:
		return Lease[T]{}, false
	}
}
