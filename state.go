package tape

import (
	"fmt"
	"os"
	"sync"
	"sync/atomic"
)

var (
	failedTests  atomic.Int64
	skippedTests atomic.Int64
	onlyTests    atomic.Bool

	endsMu sync.Mutex
	ends   []func() int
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

func CallWhenTestsEnds(name string, fn func() int) {
	if os.Getenv(name) == "" {
		return
	}
	endsMu.Lock()
	defer endsMu.Unlock()
	ends = append(ends, fn)
}

func Main(m interface{ Run() int }) int {
	code := m.Run()
	endsMu.Lock()
	hooks := ends
	ends = nil
	endsMu.Unlock()
	if len(hooks) == 0 || code != 0 || collecting() || IsOnlyTests() || IsSkipTests() || IsFailTests() {
		return code
	}
	if counting() {
		fmt.Println("TAPE_ENDS:")
	}
	for _, fn := range hooks {
		code = fn()
	}
	if counting() {
		fmt.Printf("TAPE_EXIT:%d\n", code)
	}
	return code
}
