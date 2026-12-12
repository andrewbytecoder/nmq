package utils

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

type LogConfig struct {
	lumberjackLogger *lumberjack.Logger // 文件日志写入器，支持自动切割
	level            zapcore.Level      // 日志输出级别（debug/info/warn/error/fatal
	levelKey         string             // JSON 输出中表示日志级别的字段名。
	consoleWriter    bool               // 是否将日志输出到控制台

	functionKey string
}

type productLoggerLevel struct {
	atomic  zap.AtomicLevel
	mu      sync.RWMutex
	display string
}

var productLoggerLevels sync.Map

func parseProductLogLevel(value string) (zapcore.Level, string, error) {
	display := strings.ToUpper(strings.TrimSpace(value))
	switch display {
	case "TRACE", "DEBUG":
		return zapcore.DebugLevel, display, nil
	case "INFO":
		return zapcore.InfoLevel, display, nil
	case "WARN":
		return zapcore.WarnLevel, display, nil
	case "ERROR":
		return zapcore.ErrorLevel, display, nil
	default:
		return zapcore.InfoLevel, "", fmt.Errorf("log level %q is not supported", value)
	}
}

func ValidateProductLogLevel(value string) (string, error) {
	_, display, err := parseProductLogLevel(value)
	return display, err
}

// SetProductLoggerLevel changes the threshold of a logger created by
// CreateProductZapLogger without replacing the shared logger instance.
func SetProductLoggerLevel(logger *zap.Logger, value string) (string, error) {
	level, display, err := parseProductLogLevel(value)
	if err != nil {
		return "", err
	}
	controllerValue, ok := productLoggerLevels.Load(logger)
	if !ok {
		return "", fmt.Errorf("logger does not support runtime level changes")
	}
	controller := controllerValue.(*productLoggerLevel)
	controller.atomic.SetLevel(level)
	controller.mu.Lock()
	controller.display = display
	controller.mu.Unlock()
	return display, nil
}

// GetProductLoggerLevel returns the Java-compatible display level.
func GetProductLoggerLevel(logger *zap.Logger) (string, error) {
	controllerValue, ok := productLoggerLevels.Load(logger)
	if !ok {
		return "", fmt.Errorf("logger does not support runtime level changes")
	}
	controller := controllerValue.(*productLoggerLevel)
	controller.mu.RLock()
	defer controller.mu.RUnlock()
	return controller.display, nil
}

// An Option configures a Logger.
type Option interface {
	apply(*LogConfig)
}

// optionFunc wraps a func so it satisfies the Option interface.
type optionFunc func(*LogConfig)

func (f optionFunc) apply(k *LogConfig) {
	f(k)
}

// SetLogFilename 设置日志文件名
func SetLogFilename(filename string) Option {
	return optionFunc(func(c *LogConfig) {
		c.lumberjackLogger.Filename = filename
	})
}

// SetLogMaxSize 设置日志文件最大大小（MB）
func SetLogMaxSize(maxSize int) Option {
	return optionFunc(func(c *LogConfig) {
		c.lumberjackLogger.MaxSize = maxSize
	})
}

// SetLogMaxAge 设置日志文件最大保存天数
func SetLogMaxAge(maxAge int) Option {
	return optionFunc(func(c *LogConfig) {
		c.lumberjackLogger.MaxAge = maxAge
	})
}

// SetLogMaxBackups 设置日志文件最大备份数
func SetLogMaxBackups(maxBackups int) Option {
	return optionFunc(func(c *LogConfig) {
		c.lumberjackLogger.MaxBackups = maxBackups
	})
}

// SetLogCompress 设置是否压缩日志文件
func SetLogCompress(compress bool) Option {
	return optionFunc(func(c *LogConfig) {
		c.lumberjackLogger.Compress = compress
	})
}

// SetLogLevel 设置日志级别
func SetLogLevel(level zapcore.Level) Option {
	return optionFunc(func(c *LogConfig) {
		c.level = level
	})
}

// SetLogLevelKey 设置日志级别字段名
func SetLogLevelKey(levelKey string) Option {
	return optionFunc(func(c *LogConfig) {
		c.levelKey = levelKey
	})
}

// SetLogFunctionKey 设置输出函数名字
func SetLogFunctionKey(functionKey string) Option {
	return optionFunc(func(c *LogConfig) {
		c.functionKey = functionKey
	})
}

func SetConsoleWriterSyncer(consoleWriter bool) Option {
	return optionFunc(func(c *LogConfig) {
		c.consoleWriter = consoleWriter
	})
}

// CreateProductZapLogger 创建一个生产级别的 zap 日志记录器。
func CreateProductZapLogger(op ...Option) (*zap.Logger, error) {
	logConfig := &LogConfig{
		lumberjackLogger: &lumberjack.Logger{},
	}

	for _, opt := range op {
		opt.apply(logConfig)
	}

	// 创建 zap 的核心配置
	fileWriteSyncer := zapcore.AddSync(logConfig.lumberjackLogger)

	var multiWriteSyncer zapcore.WriteSyncer
	// 组合写入器
	if logConfig.consoleWriter {
		consoleWriteSyncer := zapcore.AddSync(os.Stdout)
		multiWriteSyncer = zapcore.NewMultiWriteSyncer(fileWriteSyncer, consoleWriteSyncer)
	} else {
		multiWriteSyncer = zapcore.NewMultiWriteSyncer(fileWriteSyncer)
	}

	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder // 时间格式
	encoderConfig.LevelKey = logConfig.levelKey
	encoderConfig.FunctionKey = logConfig.functionKey
	atomicLevel := zap.NewAtomicLevelAt(logConfig.level)
	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig), // 使用 JSON 格式编码日志
		multiWriteSyncer,
		atomicLevel,
	)

	// 创建 zap logger
	logger := zap.New(core, zap.AddCaller()) // 添加调用者信息
	productLoggerLevels.Store(logger, &productLoggerLevel{
		atomic:  atomicLevel,
		display: strings.ToUpper(logConfig.level.String()),
	})
	return logger, nil
}
