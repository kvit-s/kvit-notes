package app

import (
	"runtime"
	"sync"
	"weak"

	kvitui "github.com/kvit-s/kvit-ui/kvitui"
)

// perUI keeps one value for each interface, for as long as the interface is
// used: it does not keep the interface, its fonts and its windows itself, and
// an interface no longer used takes its value with it. A value must not lead
// back to its interface, which would keep both.
type perUI[T any] struct {
	mu     sync.Mutex
	values map[weak.Pointer[kvitui.UI]]T
}

// of is the value of ui, made by create the first time it is asked for.
func (p *perUI[T]) of(ui *kvitui.UI, create func() T) T {
	key := weak.Make(ui)
	p.mu.Lock()
	v, ok := p.values[key]
	p.mu.Unlock()
	if ok {
		return v
	}
	v = create()
	p.mu.Lock()
	if p.values == nil {
		p.values = map[weak.Pointer[kvitui.UI]]T{}
	}
	p.values[key] = v
	p.mu.Unlock()
	runtime.AddCleanup(ui, p.forget, key)
	return v
}

// forget takes out the value of an interface that is gone. The runtime calls
// it on a goroutine of its own.
func (p *perUI[T]) forget(key weak.Pointer[kvitui.UI]) {
	p.mu.Lock()
	delete(p.values, key)
	p.mu.Unlock()
}
