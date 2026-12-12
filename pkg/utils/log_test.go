package utils

import (
	"path/filepath"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func TestProductLoggerLevelCanChangeAtRuntime(t *testing.T) {
	logger, err := CreateProductZapLogger(
		SetLogLevel(zapcore.InfoLevel),
		SetLogFilename(filepath.Join(t.TempDir(), "ncp.log")),
	)
	if err != nil {
		t.Fatal(err)
	}
	level, err := GetProductLoggerLevel(logger)
	if err != nil || level != "INFO" {
		t.Fatalf("initial level=%q err=%v", level, err)
	}
	if logger.Check(zap.DebugLevel, "debug") != nil {
		t.Fatal("debug log unexpectedly enabled at INFO")
	}
	level, err = SetProductLoggerLevel(logger, "debug")
	if err != nil || level != "DEBUG" {
		t.Fatalf("set DEBUG level=%q err=%v", level, err)
	}
	if logger.Check(zap.DebugLevel, "debug") == nil {
		t.Fatal("debug log not enabled after level update")
	}
	level, err = SetProductLoggerLevel(logger, "TRACE")
	if err != nil || level != "TRACE" {
		t.Fatalf("set TRACE level=%q err=%v", level, err)
	}
	if _, err := SetProductLoggerLevel(logger, "OFF"); err == nil {
		t.Fatal("unsupported level was accepted")
	}
}
