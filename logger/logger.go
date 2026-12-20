package logger

import (
	"log/slog"
	"os"
)

var logger *slog.Logger

func InitLogger() {
	logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)
}

func GetLogger() *slog.Logger {
	return logger
}