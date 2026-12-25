package closeguard

// Guard allows one pending decision per view. Use it on the UI goroutine.
type Guard struct {
	dirty   func() bool
	ask     func(func(bool))
	pending bool
}

// New builds a guard. ask must answer once, including on cancellation.
func New(dirty func() bool, ask func(func(bool))) *Guard {
	return &Guard{dirty: dirty, ask: ask}
}

// Request runs leave immediately for a clean view or after approval for a dirty one.
func (g *Guard) Request(leave func()) {
	if g.pending {
		return
	}
	if !g.dirty() {
		leave()
		return
	}
	g.pending = true
	answered := false
	g.ask(func(ok bool) {
		if answered {
			return
		}
		answered = true
		g.pending = false
		if ok {
			leave()
		}
	})
}
