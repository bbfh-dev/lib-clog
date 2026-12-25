package libclog_test

import (
	"os"
	"testing"

	libclog "codeberg.org/bbfh/lib-clog/v2"
)

func TestReporter(t *testing.T) {
	reporter := libclog.NewReporter(os.Stdout, libclog.ReportDebug)
	reporter.UseAnsi(true)
	reporter.Debug("Hello World!")
	reporter.Info("Hello World!")
	reporter.Done("Hello World!")
	reporter.Warn("Hello World!")
	reporter.Error("Hello World!")
	reporter.EnterScope()
	reporter.Error("Hello World!")
	reporter.Debug("Hello World!")
	reporter.Info("Hello World!")
	reporter.Done("Hello World!")
	reporter.Warn("Hello World!")
	reporter.EnterScope()
	reporter.Warn("Hello World!")
	reporter.Info("Hello World!")
	reporter.Done("Hello World!")
	reporter.LeaveScope()
	reporter.Error("Hello World!")
	reporter.LeaveScope()
	reporter.Debug("Hello World!")
}
