package closeguard_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/adambrett/go-fyne/pkg/closeguard"
)

func TestGuard_Request(t *testing.T) {
	// Given
	dirty := true
	var answers []func(bool)
	g := closeguard.New(func() bool { return dirty }, func(answer func(bool)) { answers = append(answers, answer) })
	count := 0
	leave := func() { count++ }
	// When
	g.Request(leave)
	g.Request(leave)
	// Then
	require.Len(t, answers, 1)
	answers[0](false)
	require.Zero(t, count)
	g.Request(leave)
	require.Len(t, answers, 2)
	answers[0](true)
	require.Zero(t, count)
	answers[1](true)
	answers[1](true)
	require.Equal(t, 1, count)
	dirty = false
	g.Request(leave)
	require.Equal(t, 2, count)
	require.Len(t, answers, 2)
}
