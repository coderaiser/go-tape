package tape

import (
	"os"
	"sync"
	"sync/atomic"
)

var (
	failedTests  atomic.Int64
	skippedTests atomic.Int64
	onlyTests    atomic.Bool

	endsMu sync.Mutex
	ends   []func()
)

func IsOnlyTests() bool {
	return onlyTests.Load() || os.Getenv("TAPE_ONLY") != ""
}

func IsSkipTests() bool {
	return skippedTests.Load() > 0
}

func IsFailTests() bool {
	return failedTests.Load() > 0
}

func CallWhenTestsEnds(fn func()) {
	endsMu.Lock()
	defer endsMu.Unlock()
	ends = append(ends, fn)
}

func Main(m interface{ Run() int }) int {
	code := m.Run()
	endsMu.Lock()
	defer endsMu.Unlock()
	for _, fn := range ends {
		fn()
	}
	ends = nil
	return code
}
