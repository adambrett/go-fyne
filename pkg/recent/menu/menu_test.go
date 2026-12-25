package menu_test

import (
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2/test"
	"github.com/stretchr/testify/require"

	"github.com/adambrett/go-fyne/pkg/recent"
	"github.com/adambrett/go-fyne/pkg/recent/menu"
)

func TestRecent_OpenRefreshAndClear(t *testing.T) {
	// Given
	app := test.NewTempApp(t)
	store := recent.New(app.Preferences(), recent.WithKeepMissing(true))
	var opened recent.Item
	m := menu.New(store, func(item recent.Item) { opened = item })
	require.True(t, m.Item.ChildMenu.Items[0].Disabled)
	first := filepath.Join(t.TempDir(), "draft.md")
	store.Add(recent.Item{Path: first})
	store.Add(recent.Item{Path: filepath.Join(t.TempDir(), "draft.md")})
	// When
	m.Refresh()
	choices := m.Item.ChildMenu.Items
	choices[1].Action()
	// Then
	require.Equal(t, first, opened.Path)
	require.NotEqual(t, choices[0].Label, choices[1].Label)
	changed := make(chan struct{})
	m.OnChanged = func() { close(changed) }
	choices[3].Action()
	<-changed
	require.Empty(t, store.Items())
	require.True(t, m.Item.ChildMenu.Items[0].Disabled)
}
