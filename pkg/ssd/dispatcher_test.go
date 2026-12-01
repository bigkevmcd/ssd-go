package ssd

import (
	"context"
	"io"
	"os"
	"strings"
	"testing"
)

// captureStdout runs fn and returns whatever it wrote to os.Stdout.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	orig := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	defer func() { os.Stdout = orig }()

	fn()
	w.Close()
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func noop(context.Context, int) (string, error) { return "", nil }

func TestRegisterFanOutWarning(t *testing.T) {
	d := NewDispatcher[string, int, string](2)

	out := captureStdout(t, func() {
		d.Register("a", noop)
		d.Register("b", noop)
	})
	if out != "" {
		t.Fatalf("no warning expected at the limit, got %q", out)
	}

	out = captureStdout(t, func() { d.Register("c", noop) })
	if !strings.Contains(out, "[SSD WARNING]") {
		t.Fatalf("expected warning when exceeding the limit, got %q", out)
	}
}

func TestRegisterExistingKeyDoesNotWarn(t *testing.T) {
	d := NewDispatcher[string, int, string](2)
	d.routes = map[string]Action[int, string]{"a": noop, "b": noop}

	out := captureStdout(t, func() { d.Register("a", noop) })
	if out != "" {
		t.Fatalf("re-registering an existing key should not warn, got %q", out)
	}
}

func TestRegisterUnlimitedFanOut(t *testing.T) {
	d := NewDispatcher[int, int, string](0)
	out := captureStdout(t, func() {
		for i := range 20 {
			d.Register(i, noop)
		}
	})
	if out != "" {
		t.Fatalf("maxFanOut 0 means unlimited, got %q", out)
	}
}

func TestDispatchUnknownKey(t *testing.T) {
	d := NewDispatcher[string, int, string](0)
	if _, err := d.Dispatch(context.Background(), "missing", 1); err == nil {
		t.Fatal("expected error for unknown key")
	}
}

func TestDispatchMiddlewareOrder(t *testing.T) {
	d := NewDispatcher[string, int, string](0)
	var trace []string
	mw := func(name string) Middleware[int, string] {
		return func(next Action[int, string]) Action[int, string] {
			return func(ctx context.Context, in int) (string, error) {
				trace = append(trace, name+":before")
				res, err := next(ctx, in)
				trace = append(trace, name+":after")
				return res, err
			}
		}
	}
	d.Use(mw("first"), mw("second"))
	d.Register("k", func(context.Context, int) (string, error) {
		trace = append(trace, "action")
		return "ok", nil
	})

	if res, err := d.Dispatch(context.Background(), "k", 1); err != nil || res != "ok" {
		t.Fatalf("Dispatch = (%q, %v)", res, err)
	}
	want := "first:before,second:before,action,second:after,first:after"
	if got := strings.Join(trace, ","); got != want {
		t.Fatalf("trace = %s, want %s", got, want)
	}
}
