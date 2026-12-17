package share

import (
	"strings"

	"share/utils"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// TraceLevel is below zap Debug. Config value: trace (any case).
const TraceLevel zapcore.Level = utils.TraceLevel

var logLevel = zap.NewAtomicLevelAt(zap.InfoLevel)

func InitLogger(app, version string) {
	if s, ok := GetConfig().GetString("server.loggerLevel"); ok {
		logLevel.SetLevel(parseLogLevel(s))
	}
	cfg := zap.NewDevelopmentConfig()
	cfg.Level = logLevel
	cfg.OutputPaths = []string{"stdout"}
	cfg.DisableStacktrace = true
	cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	cfg.EncoderConfig.EncodeLevel = encodeLevel
	logger, err := cfg.Build()
	if err != nil {
		panic(err)
	}
	zap.ReplaceGlobals(logger.With(
		zap.String("APP", app),
		zap.String("VERSION", version),
	))
}

func SetLogLevel(level string) {
	logLevel.SetLevel(parseLogLevel(level))
}

func parseLogLevel(level string) zapcore.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "trace":
		return TraceLevel
	case "":
		return zap.InfoLevel
	default:
		var l zapcore.Level
		if err := l.UnmarshalText([]byte(strings.ToLower(strings.TrimSpace(level)))); err != nil {
			return zap.InfoLevel
		}
		return l
	}
}

func encodeLevel(l zapcore.Level, enc zapcore.PrimitiveArrayEncoder) {
	if l == TraceLevel {
		enc.AppendString("TRACE")
		return
	}
	zapcore.CapitalLevelEncoder(l, enc)
}
