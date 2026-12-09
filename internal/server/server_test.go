package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestServer_ShutdownDrainsInFlightRequest(t *testing.T) {
	testCtx, cancelTest := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancelTest()
	ctx, cancelServer := context.WithCancel(testCtx)
	defer cancelServer()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	requestStarted := make(chan struct{})
	releaseRequest := make(chan struct{})
	shutdownStarted := make(chan struct{})
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(requestStarted)
		select {
		case <-releaseRequest:
			w.WriteHeader(http.StatusNoContent)
		case <-r.Context().Done():
		}
	})}
	srv.RegisterOnShutdown(func() { close(shutdownStarted) })
	t.Cleanup(func() { _ = srv.Close() })

	serverDone := make(chan error, 1)
	go func() { serverDone <- serve(ctx, listener, srv, shutdownTimeout) }()

	request, err := http.NewRequestWithContext(testCtx, http.MethodGet, "http://"+listener.Addr().String(), nil)
	if err != nil {
		t.Fatal(err)
	}
	requestDone := make(chan error, 1)
	go func() {
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			requestDone <- err
			return
		}
		closeErr := response.Body.Close()
		if response.StatusCode != http.StatusNoContent {
			requestDone <- fmt.Errorf("unexpected HTTP status %d", response.StatusCode)
			return
		}
		requestDone <- closeErr
	}()

	select {
	case <-requestStarted:
	case <-testCtx.Done():
		t.Fatal("request did not reach the server")
	}
	cancelServer()
	select {
	case <-shutdownStarted:
	case <-testCtx.Done():
		t.Fatal("server did not begin shutting down")
	}
	select {
	case err := <-serverDone:
		t.Fatalf("server exited before its active request finished: %v", err)
	default:
	}

	close(releaseRequest)
	select {
	case err := <-requestDone:
		if err != nil {
			t.Fatalf("active request did not finish: %v", err)
		}
	case <-testCtx.Done():
		t.Fatal("active request timed out")
	}
	select {
	case err := <-serverDone:
		if err != nil {
			t.Fatalf("shutdown failed: %v", err)
		}
	case <-testCtx.Done():
		t.Fatal("server did not shut down")
	}
}
