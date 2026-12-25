package browse

import (
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
)

// Defaults holds reusable settings for a file picker.
type Defaults struct {
	OpenTitle, SaveTitle string
	Filters              FileFilters
	Extension            string
	ConfirmOverwrite     bool
}

// Configured applies defaults and allows one active dialog across Open and Save.
type Configured struct {
	picker   Picker
	defaults Defaults
	busy     atomic.Bool
}

// NewConfigured wraps a picker that calls OnClosed when each dialog ends.
func NewConfigured(picker Picker, defaults Defaults) *Configured {
	return &Configured{picker: picker, defaults: defaults}
}

// Open applies file defaults unless the caller requests a folder.
func (p *Configured) Open(options OpenOptions, onSelected func(string)) {
	closed := p.begin(options.OnClosed)
	if closed == nil {
		return
	}
	options.OnClosed = closed
	if options.Title == "" {
		options.Title = p.defaults.OpenTitle
	}
	if options.Filters == nil && !options.Folder {
		options.Filters = p.defaults.Filters
	}
	p.picker.Open(options, onSelected)
}

// Save suggests an extension before the dialog confirms the destination.
func (p *Configured) Save(options SaveOptions, onSelected func(string)) {
	closed := p.begin(options.OnClosed)
	if closed == nil {
		return
	}
	options.OnClosed = closed
	if options.Title == "" {
		options.Title = p.defaults.SaveTitle
	}
	if options.Filters == nil {
		options.Filters = p.defaults.Filters
	}
	options.ConfirmOverwrite = options.ConfirmOverwrite || p.defaults.ConfirmOverwrite
	ext := strings.TrimLeft(p.defaults.Extension, ".")
	if ext != "" && options.Filename != "" && filepath.Ext(options.Filename) == "" {
		options.Filename += "." + ext
	}
	p.picker.Save(options, onSelected)
}

func (p *Configured) begin(done func()) func() {
	if !p.busy.CompareAndSwap(false, true) {
		if done != nil {
			done()
		}
		return nil
	}
	return sync.OnceFunc(func() {
		p.busy.Store(false)
		if done != nil {
			done()
		}
	})
}
