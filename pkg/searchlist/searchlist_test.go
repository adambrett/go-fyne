package searchlist_test

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/stretchr/testify/require"

	"github.com/adambrett/go-fyne/pkg/searchlist"
)

func TestList_UsesSourceIndexes(t *testing.T) {
	// Given
	test.NewTempApp(t)
	var picked []int
	l := searchlist.New([]string{"One", "Two", "One"}, func(i int) { picked = append(picked, i) })
	key := func(name fyne.KeyName) { l.Search.TypedKey(&fyne.KeyEvent{Name: name}) }
	// When
	l.Search.SetText("ONE")
	key(fyne.KeyDown)
	key(fyne.KeyReturn)
	key(fyne.KeyUp)
	key(fyne.KeyReturn)
	l.Search.SetText("absent")
	key(fyne.KeyDown)
	key(fyne.KeyReturn)
	key(fyne.KeyEscape)
	// Then
	require.Equal(t, []int{2, 0}, picked)
	require.Empty(t, l.Search.Text)
}
