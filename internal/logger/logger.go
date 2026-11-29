package logger

import (
	"fmt"
	"io"
	"log/slog"
	"os"

	"gopkg.in/natefinch/lumberjack.v2"
)

var fileLogger *lumberjack.Logger

func Setup() {
	fileLogger = &lumberjack.Logger{
		Filename: "logs/app.log",
		MaxSize:  10,
		MaxAge:   30,
		Compress: true,
	}

	multiWriter := io.MultiWriter(os.Stdout, fileLogger)

	slog.SetDefault(slog.New(slog.NewJSONHandler(multiWriter, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})))
}

func Info(msg string, args ...any) {
	slog.Info(msg, args...)
}

func Infof(format string, args ...any) {
	slog.Info(fmt.Sprintf(format, args...))
}

func Error(msg string, args ...any) {
	slog.Error(msg, args...)
}

func Sync() {
	if fileLogger == nil {
		return
	}
	_ = fileLogger.Close()
}
