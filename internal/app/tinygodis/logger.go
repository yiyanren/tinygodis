//go:build linux

package tinygodis

import (
	"os"
	"time"

	"github.com/rs/zerolog"
)

var log = initLogger()

func initLogger() zerolog.Logger {
	return zerolog.
		New(zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.DateTime}).
		Level(zerolog.TraceLevel).
		With().
		Timestamp().
		Logger()
}
