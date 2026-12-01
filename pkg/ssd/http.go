package ssd

import (
	"bytes"
	"embed"
	"html/template"
	"net/http"
)

//go:embed templates
var templateFS embed.FS

type debugPageData struct {
	Name            string
	FanOut          int
	MaxFanOut       int
	FanOutOK        bool
	MiddlewareCount int
	MermaidCode     string
}

var parsedDebugTmpl = template.Must(template.ParseFS(templateFS, "templates/debugtemplate.tmpl"))

func (vd *VisualDispatcher[Key, In, Out]) HTTPHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fanOut := len(vd.meta)
		data := debugPageData{
			Name:            vd.name,
			FanOut:          fanOut,
			MaxFanOut:       vd.maxFanOut,
			FanOutOK:        vd.maxFanOut <= 0 || fanOut <= vd.maxFanOut,
			MiddlewareCount: len(vd.middleware),
			MermaidCode:     vd.ExportMermaid(),
		}
		var body bytes.Buffer
		if err := parsedDebugTmpl.Execute(&body, data); err != nil {
			http.Error(w, "failed to render debug page", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(body.Bytes())
	})
}
