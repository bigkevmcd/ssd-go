package ssd

import (
	"context"
	"fmt"
	"slices"
)

// Action represents a function that performs a specific operation with the given input and returns an output or an error.
type Action[In any, Out any] func(ctx context.Context, input In) (Out, error)

// Middleware represents a function that wraps an action, allowing pre- and post-processing of the action's execution.
type Middleware[In any, Out any] func(next Action[In, Out]) Action[In, Out]

// Dispatcher is a generic structure that manages routing of actions based on keys, with support for middleware and fan-out limits.
type Dispatcher[Key comparable, In any, Out any] struct {
	routes     map[Key]Action[In, Out]
	middleware []Middleware[In, Out]
	maxFanOut  int
}

// NewDispatcher creates a new Dispatcher instance with the specified maximum fan-out.
func NewDispatcher[Key comparable, In any, Out any](maxFanOut int) *Dispatcher[Key, In, Out] {
	return &Dispatcher[Key, In, Out]{
		routes:    make(map[Key]Action[In, Out]),
		maxFanOut: maxFanOut,
	}
}

// Use registers one or more middleware functions to be applied to actions during dispatch.
func (d *Dispatcher[Key, In, Out]) Use(mw ...Middleware[In, Out]) {
	d.middleware = append(d.middleware, mw...)
}

// Register associates the given action with the specified key in the dispatcher.
func (d *Dispatcher[Key, In, Out]) Register(key Key, action Action[In, Out]) {
	d.routes[key] = action
	if d.maxFanOut > 0 && len(d.routes) > d.maxFanOut {
		fmt.Printf("[SSD WARNING] Dispatcher fan-out exceeded %d routes; consider sub-dispatchers.\n", d.maxFanOut)
	}
}

// Dispatch executes the action associated with the given key, applying any registered middleware.
func (d *Dispatcher[Key, In, Out]) Dispatch(ctx context.Context, key Key, input In) (Out, error) {
	action, exists := d.routes[key]
	if !exists {
		var zero Out
		return zero, fmt.Errorf("unknown transaction type: %v", key)
	}
	wrapped := action
	for _, v := range slices.Backward(d.middleware) {
		wrapped = v(wrapped)
	}

	return wrapped(ctx, input)
}
