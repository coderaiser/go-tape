package stub

import (
	"slices"
	"sync"
	"sync/atomic"
)

var sequence atomic.Int64

type Stub struct {
	mu      sync.Mutex
	name    string
	returns []any
	calls   [][]any
	order   []int64
}

func New(returns ...any) *Stub {
	return &Stub{returns: returns}
}

func (s *Stub) WithName(name string) *Stub {
	s.name = name
	return s
}

func (s *Stub) Name() string {
	return s.name
}

func (s *Stub) Call(args ...any) []any {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, append([]any{}, args...))
	s.order = append(s.order, sequence.Add(1))
	return s.returns
}

func (s *Stub) CallCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.calls)
}

func (s *Stub) Called() bool {
	return s.CallCount() > 0
}

func (s *Stub) LastArgs() []any {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.calls) == 0 {
		return nil
	}
	return s.calls[len(s.calls)-1]
}

func (s *Stub) orders() []int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.order)
}

func (s *Stub) CalledBefore(other *Stub) bool {
	first, second := s.orders(), other.orders()
	return len(first) > 0 && len(second) > 0 && first[0] < second[len(second)-1]
}

func (s *Stub) CalledAfter(other *Stub) bool {
	return other.CalledBefore(s)
}
