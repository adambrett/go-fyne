package statusbar_test

import (
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/stretchr/testify/require"

	"github.com/adambrett/go-fyne/pkg/statusbar"
)

func TestBar_NoticeAndProgressAreIndependent(t *testing.T) {
	// Given
	test.NewTempApp(t)
	b := statusbar.New("Ready")
	label := b.Content.Objects[0].(*widget.Label)
	progress := b.Content.Objects[1].(*widget.ProgressBar)
	// When
	b.Progress(2)
	b.Notify("Saved", time.Hour)
	b.SetText("Working")
	b.Notify("Copied", time.Hour)
	// Then
	require.Equal(t, "Copied", label.Text)
	require.True(t, progress.Visible())
	require.Equal(t, 1.0, progress.Value)
	b.Close()
	require.Equal(t, "Working", label.Text)
	b.Finish()
	require.False(t, progress.Visible())
	b.SetText("Idle")
	b.Notify("Ignored", 0)
	require.Equal(t, "Idle", label.Text)
}
