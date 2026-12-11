package main

import (
	"fmt"
	"io"
	"time"
)

const exitReportTimeout = 100 * time.Millisecond

func reportExitErrors(output io.Writer, err error) {
	if err == nil {
		return
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = fmt.Fprintln(output, err)
	}()
	select {
	case <-done:
	case <-time.After(exitReportTimeout):
	}
}
