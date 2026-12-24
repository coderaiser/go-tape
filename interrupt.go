package tape

import (
	"os"
	"syscall"
)

func stopState() (skip, last bool) {
	path, ok := syscall.Getenv("TAPE_STOP_FILE")
	if !ok || path == "" {
		return false, false
	}
	if _, err := os.Stat(path); err != nil {
		return false, false
	}
	path = os.Getenv("TAPE_STOP_FILE")
	file, err := os.OpenFile(path+".last", os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return true, false
	}
	_ = file.Close()
	return false, true
}
