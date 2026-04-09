package logger

import (
	"os"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var(
	log *zap.Logger

	LOG_OUTPUT = "LOG_OUTPUT"
	LOG_LEVEL = "LOG_LEVEL"
)

func init(){
	logConf := zap.Config{
		OutputPaths: []string{getOutPutLog()},
		Level: zap.NewAtomicLevelAt(getLevelLogs()),
		Encoding: "json",
		EncoderConfig: zapcore.EncoderConfig{
			LevelKey: "level",
			TimeKey:  "time",
			MessageKey: "Message",
			EncodeTime: zapcore.ISO8601TimeEncoder,
			EncodeLevel: zapcore.LowercaseLevelEncoder,
			EncodeCaller: zapcore.ShortCallerEncoder,
		},
	}
	log, _ = logConf.Build()
}

func Info(message string, fields ...zap.Field){
	log.Info(message, fields...)
	log.Sync()
}


func Error(message string, err error, fields ...zap.Field){
	fields = append(fields, zap.NamedError("error", err))
	log.Info(message, fields...)
	log.Sync()
}

func getOutPutLog()string{
	output := strings.ToLower(strings.TrimSpace(os.Getenv(LOG_OUTPUT)))
	if output == ""{
		return "stdout"
	}
	return output
}

func getLevelLogs()zapcore.Level{
	switch strings.ToLower(strings.TrimSpace(os.Getenv(LOG_LEVEL))){
	case "info":
		return zapcore.InfoLevel
	case "error":
		return zapcore.ErrorLevel
	case "debug":
		return zapcore.DebugLevel
	default:
		return zapcore.InfoLevel
	}
}
