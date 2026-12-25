package background_test

import (
	"context"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
	"github.com/stretchr/testify/require"

	"github.com/adambrett/go-fyne/pkg/background"
)

func TestJob_OnlyDeliversCurrentWork(t *testing.T) {
	// Given
	test.NewTempApp(t)
	var j background.Job
	applied := make(chan string, 2)
	started := make(chan context.Context, 1)
	finished := make(chan struct{})
	j.Start(t.Context(), func(ctx context.Context) func() {
		started <- ctx
		<-ctx.Done()
		close(finished)
		return func() { applied <- "old" }
	})
	old := <-started
	// When
	j.Start(t.Context(), func(context.Context) func() { return func() { applied <- "current" } })
	// Then
	require.ErrorIs(t, old.Err(), context.Canceled)
	<-finished
	select {
	case value := <-applied:
		require.Equal(t, "current", value)
	case <-time.After(2 * time.Second):
		t.Fatal("missing current result")
	}
	j.Close()
	j.Start(t.Context(), func(context.Context) func() { applied <- "after close"; return nil })
	require.Empty(t, applied)
}

func TestJob_CloseCancelsRunningWork(t *testing.T) {
	// Given
	test.NewTempApp(t)
	var j background.Job
	started := make(chan context.Context, 1)
	j.Start(t.Context(), func(ctx context.Context) func() { started <- ctx; <-ctx.Done(); return nil })
	ctx := <-started
	// When
	j.Close()
	// Then
	require.ErrorIs(t, ctx.Err(), context.Canceled)
}
