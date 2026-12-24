package tape

import (
	"fmt"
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

func trace(skip int) (at, stack string) {
	pcs := make([]uintptr, 32)
	n := runtime.Callers(skip+2, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	var lines []string
	for {
		frame, more := frames.Next()
		if userFrame(frame) {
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
