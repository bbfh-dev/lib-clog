package libclog_test

import (
	"net/http"
	"net/url"
	"os"
	"sync"
	"testing"
	"time"

	libclog "codeberg.org/bbfh/lib-clog/v2"
	"gotest.tools/assert"
)

func TestFormattingAuto(t *testing.T) {
	logger := libclog.NewLogger("TEST", os.Stdout)
	logger.UseLevel(libclog.LogDebug)
	print(t, logger)
	logger.UseAnsi(true)
	print(t, logger)

	other := libclog.NewLogger("", os.Stdout)
	other.UseLevel(libclog.LogInfo).
		UseAnsi(false)
	print(t, other)
}

func TestConcurrency(t *testing.T) {
	var wg sync.WaitGroup
	logger := libclog.NewLogger("TEST", os.Stdout)
	logger.UseLevel(libclog.LogInfo)
	for i := range 100 {
		wg.Go(func() {
			logger.Info("Call from routine %d", i)
		})
	}
	wg.Wait()
}

func print(t *testing.T, logger libclog.Logger) {
	logger.Trace("Something happened with id=%d", 123)
	logger.Debug("Something happened with id=%d", 123)
	logger.Info("Something happened with id=%d", 123)
	logger.Done("Something finished")
	logger.Notice("Something happened with id=%d", 123)
	logger.Warn("Something happened with id=%d", 123)
	logger.Error("Something happened with id=%d", 123)
	logger.Fatal("Something happened with id=%d", 123)
	uri, err := url.Parse("/index")
	assert.NilError(t, err)
	logger.HttpRequest(&http.Request{
		Method: "GET",
		URL:    uri,
	}, time.Now().Add(-25*time.Second), 204)
}
