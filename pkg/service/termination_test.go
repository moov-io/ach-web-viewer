package service

import (
	"errors"
	"syscall"
	"testing"
	"time"

	"github.com/moov-io/base/log"
	"github.com/stretchr/testify/require"
)

func TestAwaitTermination(t *testing.T) {
	logger := log.NewNopLogger()

	t.Run("signal", func(t *testing.T) {
		errs := make(chan error, 1)
		errs <- terminatedBySignal{signal: syscall.SIGTERM}

		AwaitTermination(logger, errs)
	})

	t.Run("error", func(t *testing.T) {
		errs := make(chan error, 1)
		errs <- errors.New("bad")

		AwaitTermination(logger, errs)
	})

	require.Equal(t, "terminated", terminatedBySignal{signal: syscall.SIGTERM}.Error())
}

func TestBootHTTPServer_Shutdown(t *testing.T) {
	errs := make(chan error, 1)
	_, shutdown := bootHTTPServer("test", nil, errs, log.NewNopLogger(), HTTPConfig{
		Bind: BindAddress{Address: "127.0.0.1:0"},
	})
	shutdown()

	// A normal shutdown is not reported as an error
	select {
	case err := <-errs:
		t.Fatalf("unexpected error after shutdown: %v", err)
	case <-time.After(250 * time.Millisecond):
	}
}

func TestBootHTTPServer_BadAddress(t *testing.T) {
	errs := make(chan error, 1)
	_, shutdown := bootHTTPServer("test", nil, errs, log.NewNopLogger(), HTTPConfig{
		Bind: BindAddress{Address: "127.0.0.1:-1"},
	})
	defer shutdown()

	select {
	case err := <-errs:
		require.Error(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("expected a listen error")
	}
}
