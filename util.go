package dt

import (
	"io"
	"log"
)

func LogOnErrFunc(errFunc func() error) {
	LogOnErr(errFunc())
}

func LogOnErr(err error) {
	if err != nil {
		Logf("Operation failed", err)
	}
}

func CloseOrLog(c io.Closer) {
	err := c.Close()
	if err != nil {
		Logf("Failed to close", err)
	}
}

// Logf writes msg and err to the standard log package, and also to the logger
// set by SetLogger if there is one. It is safe for concurrent use.
func Logf(msg string, err error) {
	l := logger.Load()
	if l != nil {
		l.Warn(msg, "error", err)
	}
	log.Printf("%s; error=%v", msg, err)
}
