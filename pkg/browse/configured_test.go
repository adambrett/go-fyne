package browse_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/adambrett/go-fyne/pkg/browse"
)

type picker struct {
	opened   []browse.OpenOptions
	saved    []browse.SaveOptions
	selected func(string)
}

func (p *picker) Open(o browse.OpenOptions, selected func(string)) {
	p.opened = append(p.opened, o)
	p.selected = selected
}

func (p *picker) Save(o browse.SaveOptions, selected func(string)) {
	p.saved = append(p.saved, o)
	p.selected = selected
}

func TestConfigured_DefaultsAndOverrides(t *testing.T) {
	// Given
	backend := &picker{}
	filters := browse.FileFilters{{Name: "Markdown", Patterns: []string{"*.md"}}}
	p := browse.NewConfigured(backend, browse.Defaults{OpenTitle: "Open text", SaveTitle: "Save text", Extension: ".md", Filters: filters, ConfirmOverwrite: true})
	var path string
	// When
	p.Save(browse.SaveOptions{Filename: "Notes"}, func(s string) { path = s })
	backend.selected("chosen.txt")
	backend.saved[0].OnClosed()
	p.Save(browse.SaveOptions{Title: "Export", Filename: "Notes.txt", Filters: browse.FileFilters{}}, nil)
	backend.saved[1].OnClosed()
	p.Open(browse.OpenOptions{}, nil)
	backend.opened[0].OnClosed()
	p.Open(browse.OpenOptions{Title: "Folder", Folder: true}, nil)
	// Then
	require.Equal(t, "chosen.txt", path)
	require.Equal(t, "Notes.md", backend.saved[0].Filename)
	require.Equal(t, "Save text", backend.saved[0].Title)
	require.True(t, backend.saved[0].ConfirmOverwrite)
	require.Equal(t, filters, backend.saved[0].Filters)
	require.Equal(t, "Notes.txt", backend.saved[1].Filename)
	require.Equal(t, "Export", backend.saved[1].Title)
	require.Empty(t, backend.saved[1].Filters)
	require.Equal(t, filters, backend.opened[0].Filters)
	require.Equal(t, "Open text", backend.opened[0].Title)
	require.Equal(t, "Folder", backend.opened[1].Title)
	require.Nil(t, backend.opened[1].Filters)
}

func TestConfigured_CancellationAndDuplicateClose(t *testing.T) {
	// Given
	backend := &picker{}
	p := browse.NewConfigured(backend, browse.Defaults{})
	var closed int
	done := func() { closed++ }
	p.Open(browse.OpenOptions{OnClosed: done}, nil)
	// When
	p.Save(browse.SaveOptions{OnClosed: done}, nil)
	require.Empty(t, backend.saved)
	backend.opened[0].OnClosed()
	p.Save(browse.SaveOptions{}, nil)
	backend.opened[0].OnClosed()
	p.Open(browse.OpenOptions{}, nil)
	// Then
	require.Equal(t, 2, closed)
	require.Len(t, backend.saved, 1)
	require.Len(t, backend.opened, 1)
}
