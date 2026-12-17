package utils

import "go.uber.org/zap/zapcore"

// TraceLevel is one step below zap Debug so server.loggerLevel=trace still works.
const TraceLevel zapcore.Level = zapcore.DebugLevel - 1
