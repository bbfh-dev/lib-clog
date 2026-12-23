package libclog_test

import (
	"os"
	"testing"

	libclog "codeberg.org/bbfh/lib-clog/v2"
)

func TestReporter(t *testing.T) {
	reporter := libclog.NewReporter(os.Stdout, libclog.ReportDebug)
	reporter.UseAnsi(true)
	reporter.Debug(0, "Hello World!")
	reporter.Info(0, "Hello World!")
	reporter.Done(0, "Hello World!")
	reporter.Warn(0, "Hello World!")
	reporter.Error(0, "Hello World!")
	reporter.Error(1, "Hello World!")
	reporter.Debug(1, "Hello World!")
	reporter.Info(1, "Hello World!")
	reporter.Done(1, "Hello World!")
	reporter.Warn(1, "Hello World!")
	reporter.Warn(2, "Hello World!")
	reporter.Info(2, "Hello World!")
	reporter.Done(2, "Hello World!")
	reporter.Error(2, "Hello World!")
	reporter.Debug(2, "Hello World!")
}
