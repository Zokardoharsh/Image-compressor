package loggers

import (
	"os"

	kitlog "github.com/go-kit/log"
	"github.com/go-kit/log/level"
)

// Logger is the global logger instance.
var Logger kitlog.Logger

func init() {
	Logger = kitlog.NewLogfmtLogger(os.Stdout)

	// Adds timestamp and caller information.
	Logger = kitlog.With(
		Logger,
		"ts", kitlog.DefaultTimestampUTC,
		"caller", kitlog.DefaultCaller,
	)

	// Optional: allow all log levels.
	Logger = level.NewFilter(Logger, level.AllowAll())
}
