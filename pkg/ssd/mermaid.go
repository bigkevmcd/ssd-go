package ssd

import (
	"fmt"
	"reflect"
	"runtime"
	"sort"
	"strings"
)

// RouteMeta contains metadata about a registered route, including its handler name, input and output descriptions, and any calls it makes.
type RouteMeta struct {
	HandlerName string
	InputDesc   string
	OutputDesc  string
	Calls       []string
}

// VisualDispatcher wraps a Dispatcher and adds metadata for visualization purposes.
type VisualDispatcher[Key comparable, In any, Out any] struct {
	*Dispatcher[Key, In, Out]
	name string
	meta map[Key]RouteMeta
}

// NewVisualDispatcher creates a new VisualDispatcher with the given name and maximum fan-out.
func NewVisualDispatcher[Key comparable, In any, Out any](name string, maxFanOut int) *VisualDispatcher[Key, In, Out] {
	return &VisualDispatcher[Key, In, Out]{
		Dispatcher: NewDispatcher[Key, In, Out](maxFanOut),
		name:       name,
		meta:       make(map[Key]RouteMeta),
	}
}

// RegisterWithMeta registers a route with the dispatcher and stores its metadata for visualization purposes.
func (vd *VisualDispatcher[Key, In, Out]) RegisterWithMeta(key Key, action Action[In, Out], calls ...string) {
	vd.Dispatcher.Register(key, action)
	var zeroIn In
	var zeroOut Out
	vd.meta[key] = RouteMeta{
		HandlerName: funcName(action),
		InputDesc:   describeType(reflect.TypeOf(zeroIn)),
		OutputDesc:  describeType(reflect.TypeOf(zeroOut)),
		Calls:       calls,
	}
}

func (vd *VisualDispatcher[Key, In, Out]) ExportMermaid() string {
	var b strings.Builder
	b.WriteString("flowchart TD\n")

	fanOut := len(vd.meta)

	fanOutWarning := ""
	if vd.maxFanOut > 0 && fanOut > vd.maxFanOut {
		fanOutWarning = " ⚠️ HIGH FAN-OUT"
	}
	topNode := "Dispatcher"

	if len(vd.middleware) > 0 {
		b.WriteString(fmt.Sprintf(" Boss[\"%s Coordinator Boss<br/>(%d Middleware Layers)\"]\n", vd.name, len(vd.middleware)))
		b.WriteString(fmt.Sprintf(" Dispatcher[\"%s Transaction Center<br/>(Fan-Out: %d%s)\"]\n", vd.name, fanOut, fanOutWarning))
		b.WriteString(" Boss --> Dispatcher\n")
	} else {
		b.WriteString(fmt.Sprintf(" Dispatcher[\"%s Transaction Center<br/>(Fan-Out: %d%s)\"]\n", vd.name, fanOut, fanOutWarning))
	}
	keys := make([]string, 0, len(vd.meta))
	keyLookup := make(map[string]Key, len(vd.meta))
	for k := range vd.meta {
		ks := fmt.Sprintf("%v", k)
		keys = append(keys, ks)
		keyLookup[ks] = k
	}
	sort.Strings(keys)
	utilFanIn := make(map[string]int)
	for _, m := range vd.meta {
		for _, u := range m.Calls {
			utilFanIn[u]++
		}
	}
	sharedNodes := make(map[string]string)
	for i, ks := range keys {
		m := vd.meta[keyLookup[ks]]
		workerID := fmt.Sprintf("Worker_%d", i)
		b.WriteString(fmt.Sprintf(" %s[\"%s\"]\n", workerID, m.HandlerName))
		edgeLabel := fmt.Sprintf("key: %s<br/>in: %s → out: %s", ks, m.InputDesc, m.OutputDesc)
		b.WriteString(fmt.Sprintf(" %s -->|\"%s\"| %s\n", topNode, edgeLabel, workerID))
		for _, util := range m.Calls {
			utilID, exists := sharedNodes[util]
			if !exists {
				utilID = fmt.Sprintf("Util_%d", len(sharedNodes))
				sharedNodes[util] = utilID
				count := utilFanIn[util]
				label := util
				if count > 1 {
					label = fmt.Sprintf("%s<br/>(High Fan-In: %d)", util, count)
				}
				b.WriteString(fmt.Sprintf(" %s[(\"%s\")]\n", utilID, label))
			}
			b.WriteString(fmt.Sprintf(" %s --> %s\n", workerID, utilID))
		}
	}
	b.WriteString(" classDef boss fill:#f3e8ff,stroke:#7e22ce,stroke-width:2px;\n")
	b.WriteString(" classDef center fill:#e0f2fe,stroke:#0284c7,stroke-width:2px;\n")
	b.WriteString(" classDef cluster fill:#fef3c7,stroke:#d97706,stroke-width:2px;\n")
	b.WriteString(" classDef highFanIn fill:#dcfce7,stroke:#15803d,stroke-width:2px;\n")
	if len(vd.middleware) > 0 {
		b.WriteString(" class Boss boss;\n")
	}
	b.WriteString(" class Dispatcher center;\n")
	for util, utilID := range sharedNodes {
		if utilFanIn[util] > 1 {
			b.WriteString(fmt.Sprintf(" class %s highFanIn;\n", utilID))
		} else {
			b.WriteString(fmt.Sprintf(" class %s cluster;\n", utilID))
		}
	}
	return b.String()
}

func funcName(fn any) string {
	if fn == nil {
		return "anonymous"
	}
	v := reflect.ValueOf(fn)

	if v.Kind() != reflect.Func {
		return "unknown"
	}

	full := runtime.FuncForPC(v.Pointer()).Name()
	if idx := strings.LastIndex(full, "."); idx != -1 {
		return full[idx+1:]
	}
	return full
}

func describeType(t reflect.Type) string {
	if t == nil {
		return "any"
	}

	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	name := t.Name()
	if name == "" {
		name = t.String()
	}

	if t.Kind() == reflect.Struct {
		return fmt.Sprintf("%s (%d fields)", name, t.NumField())
	}

	return name
}
