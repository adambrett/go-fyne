package commitentry_test

import (
	"errors"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"github.com/stretchr/testify/require"

	"github.com/adambrett/go-fyne/pkg/commitentry"
)

func TestEntry_CommitCancelAndValidate(t *testing.T) {
	// Given
	test.NewTempApp(t)
	var saved []string
	e := commitentry.New("First", func(s string) { saved = append(saved, s) })
	e.Validator = func(s string) error {
		if s == "" {
			return errors.New("required")
		}
		return nil
	}
	// When
	e.SetText("Second")
	require.Empty(t, saved)
	e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	e.FocusLost()
	e.SetText("")
	require.False(t, e.Commit())
	e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	// Then
	require.Equal(t, "Second", e.Text)
	require.Equal(t, []string{"Second"}, saved)
	e.SetText("Third")
	e.FocusLost()
	require.Equal(t, []string{"Second", "Third"}, saved)
}
