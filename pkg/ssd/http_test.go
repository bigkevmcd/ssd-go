package ssd

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPHandlerRendersEmbeddedTemplate(t *testing.T) {
	const dispatcherName = "<b>BankAPI</b>"
	vd := NewVisualDispatcher[string, int, string](dispatcherName, 2)
	vd.RegisterWithMeta("deposit", func(context.Context, int) (string, error) {
		return "", nil
	})

	response := httptest.NewRecorder()
	vd.HTTPHandler().ServeHTTP(response, httptest.NewRequest("GET", "/debug/ssd", nil))

	if response.Code != 200 {
		t.Fatalf("unexpected status: got %d, want %d", response.Code, 200)
	}
	if got := response.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Fatalf("unexpected content type: got %q", got)
	}

	body := response.Body.String()
	for _, want := range []string{
		"<title>&lt;b&gt;BankAPI&lt;/b&gt; — Page-Jones Structure Chart</title>",
		"Boss Layers: 0",
		"Fan-Out: 1 / 2",
		"flowchart TD",
		"deposit",
		"https://cdn.jsdelivr.net/npm/mermaid@11/dist/mermaid.esm.min.mjs",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("rendered response is missing %q", want)
		}
	}
}
