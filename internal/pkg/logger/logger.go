package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Log *zap.Logger

//	func InitLogger() {
//		encoderConfig := zapcore.EncoderConfig{
//			TimeKey:      "time",
//			LevelKey:     "level",
//			MessageKey:   "msg",
//			CallerKey:    "caller",
//			EncodeLevel:  zapcore.LowercaseLevelEncoder,
//			EncodeTime:   zapcore.ISO8601TimeEncoder,
//			EncodeCaller: zapcore.ShortCallerEncoder,
//		}
//
//		core := zapcore.NewCore(
//			zapcore.NewJSONEncoder(encoderConfig),
//			zapcore.AddSync(os.Stdout),
//			zap.InfoLevel,
//		)
//
//		Log = zap.New(core, zap.AddCaller())
//	}
func InitLogger(level string) {
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:      "time",
		LevelKey:     "level",
		MessageKey:   "msg",
		CallerKey:    "caller",
		EncodeLevel:  zapcore.LowercaseLevelEncoder,
		EncodeTime:   zapcore.ISO8601TimeEncoder,
		EncodeCaller: zapcore.ShortCallerEncoder,
	}

	var logLevel zapcore.Level
	switch level {
	case "debug":
		logLevel = zap.DebugLevel
	case "warn":
		logLevel = zap.WarnLevel
	case "error":
		logLevel = zap.ErrorLevel
	default:
		logLevel = zap.InfoLevel
	}

	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig),
		zapcore.AddSync(os.Stdout),
		logLevel,
	)

	Log = zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))
}
