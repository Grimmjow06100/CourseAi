package sqs

import (
	"context"
	"time"

	"github.com/Grimmjow06100/course-ai/backend/internal/shared/diagnostic"
)

// keepInvisible extends the visibility of a command until the returned function is called, so that no other
// consumer computes it meanwhile.
func (w *ResultWorker) keepInvisible(ctx context.Context, receipt string) (stop func()) {
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(w.config.HeartbeatInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				changeCtx, stopChange := context.WithTimeout(ctx, w.config.CleanupTimeout)
				err := w.commands.Defer(changeCtx, receipt, w.config.LeaseDuration)
				stopChange()
				if err != nil && ctx.Err() == nil {
					w.logger.WarnContext(ctx, "cannot extend generation command visibility", "error_code", diagnostic.Code(err))
				}
			}
		}
	}()
	return func() {
		cancel()
		<-done
	}
}

func (w *ResultWorker) acknowledge(ctx context.Context, receipt string) {
	ackCtx, stop := context.WithTimeout(context.WithoutCancel(ctx), w.config.CleanupTimeout)
	defer stop()
	if err := w.commands.Acknowledge(ackCtx, receipt); err != nil {
		w.logger.WarnContext(ctx, "cannot acknowledge generation command", "error_code", diagnostic.Code(err))
	}
}
