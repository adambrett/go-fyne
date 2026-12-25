package background

import (
	"context"

	"fyne.io/fyne/v2"
)

// Job owns one replaceable operation. Its zero value is ready to use.
// Call its methods from the UI goroutine.
type Job struct {
	cancel context.CancelFunc
	closed bool
}

// Start cancels the previous operation and runs work in a goroutine.
// Return a UI update from work, or nil when there is nothing to deliver.
func (j *Job) Start(parent context.Context, work func(context.Context) func()) {
	if j.closed {
		return
	}
	j.Cancel()
	ctx, cancel := context.WithCancel(parent)
	j.cancel = cancel
	go func() {
		if ctx.Err() != nil {
			return
		}
		apply := work(ctx)
		if ctx.Err() != nil || apply == nil {
			cancel()
			return
		}
		fyne.Do(func() {
			defer cancel()
			if ctx.Err() == nil {
				apply()
			}
		})
	}()
}

// Cancel drops any pending update. A later Start can reuse the job.
func (j *Job) Cancel() {
	if j.cancel != nil {
		j.cancel()
		j.cancel = nil
	}
}

// Close cancels work and permanently stops new submissions.
func (j *Job) Close() { j.closed = true; j.Cancel() }
