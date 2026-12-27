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
	case "verbose":
		return zap.DebugLevel
	case "warning", "warn":
		return zap.WarnLevel
	case "critical", "fatal":
		return zap.ErrorLevel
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

// LoggerWithLevel возвращает логгер с уровнем плагина. NOTSET и пустая строка уровень не меняют.
func LoggerWithLevel(logger *zap.Logger, level string) *zap.Logger {
	if logger == nil {
		logger = zap.L()
	}
	level = strings.TrimSpace(level)
	if level == "" || strings.EqualFold(level, "NOTSET") {
		return logger
	}
	return logger.WithOptions(zap.WrapCore(func(core zapcore.Core) zapcore.Core {
		return &fixedLevelCore{Core: core, level: parseLogLevel(level)}
	}))
}

// fixedLevelCore пишет в тот же приёмник, но проверяет уровень плагина.
type fixedLevelCore struct {
	zapcore.Core
	level zapcore.Level
}

func (c *fixedLevelCore) Enabled(level zapcore.Level) bool {
	return level >= c.level
}

func (c *fixedLevelCore) Level() zapcore.Level {
	return c.level
}

func (c *fixedLevelCore) With(fields []zapcore.Field) zapcore.Core {
	return &fixedLevelCore{Core: c.Core.With(fields), level: c.level}
}

func (c *fixedLevelCore) Check(entry zapcore.Entry, checked *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if c.Enabled(entry.Level) {
		return checked.AddCore(entry, c)
	}
	return checked
}

func encodeLevel(l zapcore.Level, enc zapcore.PrimitiveArrayEncoder) {
	if l == TraceLevel {
		enc.AppendString("TRACE")
		return
	}
	zapcore.CapitalLevelEncoder(l, enc)
}
