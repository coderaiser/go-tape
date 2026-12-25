package tape

import (
	"fmt"
	"go/ast"
	"reflect"
	"runtime"
	"strings"
)

const modulePath = "github.com/coderaiser/go-tape"

func userFrame(frame runtime.Frame) bool {
	if frame.File == "" || strings.HasPrefix(frame.Function, "runtime.") || strings.HasPrefix(frame.Function, "testing.") {
		return false
	}
	if strings.HasSuffix(frame.File, "_test.go") {
		return true
	}
	return !strings.HasPrefix(frame.Function, modulePath+".")
}

func trace(skip int, helpers ...string) (at, stack string) {
	pcs := make([]uintptr, 32)
	n := runtime.Callers(skip+2, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	var lines []string
	for {
		frame, more := frames.Next()
		if userFrame(frame) && helperName(frame.Function, helpers) == "" {
			location := fmt.Sprintf("%s:%d", frame.File, frame.Line)
			if at == "" {
				at = location
			}
			lines = append(lines, fmt.Sprintf("at %s (%s)", frame.Function, location))
		}
		if !more {
			break
		}
	}
	return at, strings.Join(lines, "\n")
}

func indent(stack string) string {
	if stack == "" {
		return ""
	}
	return "    " + strings.ReplaceAll(stack, "\n", "\n    ")
}

func errorLine(message string) string {
	if strings.HasPrefix(message, "Error: ") {
		return message
	}
	return "Error: " + message
}

const operatorPrefix = "Object."

func operatorAt() string {
	pcs := make([]uintptr, 32)
	n := runtime.Callers(2, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	var operator runtime.Frame
	for more := true; more; {
		var frame runtime.Frame
		frame, more = frames.Next()
		if userFrame(frame) {
			break
		}
		if strings.HasPrefix(frame.Function, modulePath+".(*T).") {
			operator = frame
		}
	}
	name := strings.TrimPrefix(operator.Function, modulePath+".(*T).")
	return fmt.Sprintf("%s%s (file://%s:%d)", operatorPrefix, lowerFirst(name), operator.File, operator.Line)
}

func lowerFirst(name string) string {
	if name == "" {
		return ""
	}
	return strings.ToLower(name[:1]) + name[1:]
}

func helperPrefixes(value any) []string {
	kind := reflect.TypeOf(value)
	if kind != nil && kind.Kind() == reflect.Pointer {
		kind = kind.Elem()
	}
	if kind == nil || kind.Name() == "" || kind == reflect.TypeFor[T]() {
		return nil
	}
	name, _, generic := strings.Cut(kind.Name(), "[")
	if generic {
		name += "[...]"
	}
	path := kind.PkgPath()
	return []string{path + "." + name + ".", path + ".(*" + name + ")."}
}

func helperName(function string, helpers []string) string {
	for _, prefix := range helpers {
		method, found := strings.CutPrefix(function, prefix)
		if found {
			method, _, _ = strings.Cut(method, ".")
			return method
		}
	}
	return ""
}

func calledHelper(helpers []string) string {
	pcs := make([]uintptr, 32)
	n := runtime.Callers(2, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	found := ""
	for {
		frame, more := frames.Next()
		if name := helperName(frame.Function, helpers); ast.IsExported(name) {
			found = name
		}
		if !more {
			return lowerFirst(found)
		}
	}
}
