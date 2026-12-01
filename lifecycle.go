package fx

import (
	"context"
	"sync"
)

// Lifecycle manages the startup and shutdown of components.
type Lifecycle struct {
	mu       sync.Mutex
	started  bool
	stopped  bool
	hooks    []Hook
}

// Hook represents a function that is called during the lifecycle of the application.
type Hook struct {
	OnStart func(ctx context.Context) error
	OnStop  func(ctx context.Context) error
}

// NewLifecycle creates a new Lifecycle instance.
func NewLifecycle() *Lifecycle {
	return &Lifecycle{}
}

// Append adds a hook to the lifecycle.
func (l *Lifecycle) Append(hook Hook) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.hooks = append(l.hooks, hook)
}

// Start executes all OnStart hooks in order.
func (l *Lifecycle) Start(ctx context.Context) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.started {
		return nil
	}

	for _, hook := range l.hooks {
		if hook.OnStart != nil {
			if err := hook.OnStart(ctx); err != nil {
				return err
			}
		}
	}

	l.started = true
	return nil
}

// Stop executes all OnStop hooks in reverse order.
// Even if a prior hook returns context.Canceled or context.DeadlineExceeded,
// subsequent hooks will still be executed.
func (l *Lifecycle) Stop(ctx context.Context) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.stopped {
		return nil
	}

	var firstErr error

	// Execute hooks in reverse order
	for i := len(l.hooks) - 1; i >= 0; i-- {
		hook := l.hooks[i]
		if hook.OnStop != nil {
			err := hook.OnStop(ctx)
			if err != nil {
				// If the error is context.Canceled or context.DeadlineExceeded,
				// we still continue executing other hooks.
				if err == context.Canceled || err == context.DeadlineExceeded {
					if firstErr == nil {
						firstErr = err
					}
					continue
				}
				// For other errors, we record the first error and continue
				if firstErr == nil {
					firstErr = err
				}
				continue
			}
		}
	}

	l.stopped = true
	return firstErr
}
