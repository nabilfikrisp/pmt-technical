package server

import (
	"bufio"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"testing"
	"time"
)

const (
	shortHTTPTimeout = 100 * time.Millisecond
	testIODeadline   = 3 * time.Second
)

func TestServer_ReadHeaderTimeout_ClosesIncompleteRequest(t *testing.T) {
	srv := &http.Server{ReadHeaderTimeout: shortHTTPTimeout, Handler: http.NotFoundHandler()}
	client := sendTimeoutTestRequest(t, srv, "GET / HTTP/1.1\r\nHost: localhost\r\n")
	if _, err := client.ReadByte(); !errors.Is(err, io.EOF) {
		t.Fatalf("expected the server to close the incomplete request, got %v", err)
	}
}

func TestServer_ReadTimeout_StopsReadingIncompleteBody(t *testing.T) {
	read := make(chan error, 1)
	srv := &http.Server{
		ReadTimeout: shortHTTPTimeout,
		Handler: http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			_, err := io.Copy(io.Discard, r.Body)
			read <- err
		}),
	}
	sendTimeoutTestRequest(t, srv, "POST / HTTP/1.1\r\nHost: localhost\r\nContent-Length: 10\r\n\r\nx")
	requireServerTimeout(t, read)
}

func TestServer_WriteTimeout_RejectsLateResponse(t *testing.T) {
	written := make(chan error, 1)
	srv := &http.Server{
		WriteTimeout: shortHTTPTimeout,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			time.Sleep(2 * shortHTTPTimeout)
			written <- http.NewResponseController(w).Flush()
		}),
	}
	sendTimeoutTestRequest(t, srv, "GET / HTTP/1.1\r\nHost: localhost\r\n\r\n")
	requireServerTimeout(t, written)
}

func TestServer_IdleTimeout_ClosesKeepAliveConnection(t *testing.T) {
	srv := &http.Server{
		IdleTimeout: shortHTTPTimeout,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}),
	}
	client := sendTimeoutTestRequest(t, srv, "GET / HTTP/1.1\r\nHost: localhost\r\n\r\n")
	response, err := http.ReadResponse(client, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := response.Body.Close(); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusNoContent || response.Close {
		t.Fatalf("expected a successful keep-alive response, got %d with close=%t", response.StatusCode, response.Close)
	}
	if _, err := client.ReadByte(); !errors.Is(err, io.EOF) {
		t.Fatalf("expected the server to close the idle connection, got %v", err)
	}
}

func sendTimeoutTestRequest(t *testing.T, srv *http.Server, request string) *bufio.Reader {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- serve(t.Context(), listener, srv, shutdownTimeout) }()
	t.Cleanup(func() {
		if err := srv.Close(); err != nil {
			t.Error(err)
		}
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(testIODeadline):
			t.Error("test server did not stop")
		}
	})

	conn, err := net.DialTimeout("tcp", listener.Addr().String(), testIODeadline)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if err := conn.SetDeadline(time.Now().Add(testIODeadline)); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(conn, request); err != nil {
		t.Fatal(err)
	}
	return bufio.NewReader(conn)
}

func requireServerTimeout(t *testing.T, result <-chan error) {
	t.Helper()
	select {
	case err := <-result:
		if !errors.Is(err, os.ErrDeadlineExceeded) {
			t.Fatalf("expected a server-side deadline error, got %v", err)
		}
	case <-time.After(testIODeadline):
		t.Fatal("server did not report a timeout")
	}
}
