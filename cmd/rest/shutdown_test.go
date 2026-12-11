package main

import (
	"errors"
	"io"
	"testing"
	"time"
)

func TestShutdownReportReturnsWhenStderrIsBlocked(t *testing.T) {
	t.Parallel()

	reader, writer := io.Pipe()
	t.Cleanup(func() { _ = reader.Close() })
	t.Cleanup(func() { _ = writer.Close() })
	returned := make(chan struct{})
	go func() {
		reportExitErrors(writer, errors.New("server failed to start"))
		close(returned)
	}()

	select {
	case <-returned:
	case <-time.After(time.Second):
		t.Fatal("reporting an exit error waited for stderr")
	}
}
