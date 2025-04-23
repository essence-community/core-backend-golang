package share

import (
	"time"

	log "github.com/phuslu/log"
)

func InitLogger(app string, version string) {
	log.DefaultLogger = log.Logger{
		TimeFormat:   time.RFC3339,
		Level:        log.InfoLevel,
		TimeLocation: time.Local,
		Context:      log.NewContext(nil).Str("APP", app).Str("VERSION", version).Value(),
		Caller:       1,
		Writer: &log.ConsoleWriter{
			ColorOutput:    true,
			QuoteString:    true,
			EndWithMessage: true,
		},
	}
	if level, ok := GetConfig().GetString("server.loggerLevel"); ok {
		log.DefaultLogger.SetLevel(log.ParseLevel(level))
	}
}
