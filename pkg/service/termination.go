// generated-from:1707fd7fce48bdd1cbfbbd9efcc7347ad3bdc8b6b8286d28dde59f4d919c4df0 DO NOT REMOVE, DO UPDATE

package service

import (
	"errors"
	"os"
	"os/signal"
	"syscall"

	"github.com/moov-io/base/log"
)

// terminatedBySignal is sent when the process receives SIGINT or SIGTERM. It is a normal shutdown.
type terminatedBySignal struct {
	signal os.Signal
}

func (t terminatedBySignal) Error() string {
	return t.signal.String()
}

func NewTerminationListener() chan error {
	errs := make(chan error)
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
		errs <- terminatedBySignal{signal: <-c}
	}()

	return errs
}

func AwaitTermination(logger log.Logger, terminationListener chan error) {
	err := <-terminationListener
	if err == nil {
		return
	}

	var sig terminatedBySignal
	if errors.As(err, &sig) {
		logger.Info().Logf("Terminated: %v", err)
		return
	}
	_ = logger.Fatal().LogErrorf("Terminated: %v", err)
}
