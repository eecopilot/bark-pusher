package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"runtime"
	"strings"
	"time"
)

// LogLevel 日志级别
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
	FATAL
)

var levelNames = map[LogLevel]string{
	DEBUG: "DEBUG",
	INFO:  "INFO",
	WARN:  "WARN",
	ERROR: "ERROR",
	FATAL: "FATAL",
}

var levelColors = map[LogLevel]string{
	DEBUG: "\033[36m", // 青色
	INFO:  "\033[32m", // 绿色
	WARN:  "\033[33m", // 黄色
	ERROR: "\033[31m", // 红色
	FATAL: "\033[35m", // 紫色
}

// Logger 结构体
type Logger struct {
	level      LogLevel
	output     io.Writer
	prefix     string
	colorized  bool
	structured bool
}

var defaultLogger *Logger

// 初始化默认日志器
func init() {
	defaultLogger = &Logger{
		level:      INFO,
		output:     os.Stdout,
		prefix:     "",
		colorized:  true,
		structured: true,
	}
}

// SetLevel 设置日志级别
func SetLevel(level LogLevel) {
	defaultLogger.level = level
}

// SetLevelByString 通过字符串设置日志级别
func SetLevelByString(levelStr string) {
	switch strings.ToUpper(levelStr) {
	case "DEBUG":
		SetLevel(DEBUG)
	case "INFO":
		SetLevel(INFO)
	case "WARN", "WARNING":
		SetLevel(WARN)
	case "ERROR":
		SetLevel(ERROR)
	case "FATAL":
		SetLevel(FATAL)
	default:
		SetLevel(INFO)
	}
}

// SetOutput 设置输出目标
func SetOutput(w io.Writer) {
	defaultLogger.output = w
}

// SetPrefix 设置日志前缀
func SetPrefix(prefix string) {
	defaultLogger.prefix = prefix
}

// SetColorized 设置是否使用颜色
func SetColorized(colorized bool) {
	defaultLogger.colorized = colorized
}

// SetStructured 设置是否使用结构化日志
func SetStructured(structured bool) {
	defaultLogger.structured = structured
}

// 内部日志函数
func (l *Logger) log(level LogLevel, format string, args ...interface{}) {
	if level < l.level {
		return
	}

	now := time.Now()
	message := fmt.Sprintf(format, args...)
	
	// 获取调用者信息
	_, file, line, ok := runtime.Caller(3)
	caller := "unknown"
	if ok {
		parts := strings.Split(file, "/")
		if len(parts) > 0 {
			caller = fmt.Sprintf("%s:%d", parts[len(parts)-1], line)
		}
	}

	var logLine string
	if l.structured {
		// 结构化日志格式
		logLine = fmt.Sprintf("[%s] %s %s %s - %s\n",
			now.Format("2006-01-02 15:04:05.000"),
			levelNames[level],
			l.prefix,
			caller,
			message,
		)
	} else {
		// 简单格式
		logLine = fmt.Sprintf("%s [%s] %s%s\n",
			now.Format("15:04:05"),
			levelNames[level],
			l.prefix,
			message,
		)
	}

	// 添加颜色
	if l.colorized {
		color := levelColors[level]
		reset := "\033[0m"
		logLine = color + logLine + reset
	}

	l.output.Write([]byte(logLine))
	
	// 如果是FATAL级别，退出程序
	if level == FATAL {
		os.Exit(1)
	}
}

// Debug 记录调试级别日志
func Debug(format string, args ...interface{}) {
	defaultLogger.log(DEBUG, format, args...)
}

// Info 记录信息级别日志
func Info(format string, args ...interface{}) {
	defaultLogger.log(INFO, format, args...)
}

// Warn 记录警告级别日志
func Warn(format string, args ...interface{}) {
	defaultLogger.log(WARN, format, args...)
}

// Error 记录错误级别日志
func Error(format string, args ...interface{}) {
	defaultLogger.log(ERROR, format, args...)
}

// Fatal 记录致命错误级别日志并退出程序
func Fatal(format string, args ...interface{}) {
	defaultLogger.log(FATAL, format, args...)
}

// WithField 创建带字段的日志条目
func WithField(key, value string) *LogEntry {
	return &LogEntry{
		logger: defaultLogger,
		fields: map[string]interface{}{key: value},
	}
}

// WithFields 创建带多个字段的日志条目
func WithFields(fields map[string]interface{}) *LogEntry {
	return &LogEntry{
		logger: defaultLogger,
		fields: fields,
	}
}

// LogEntry 带字段的日志条目
type LogEntry struct {
	logger *Logger
	fields map[string]interface{}
}

// WithField 添加字段
func (e *LogEntry) WithField(key string, value interface{}) *LogEntry {
	e.fields[key] = value
	return e
}

// Debug 记录调试级别日志
func (e *LogEntry) Debug(format string, args ...interface{}) {
	e.log(DEBUG, format, args...)
}

// Info 记录信息级别日志
func (e *LogEntry) Info(format string, args ...interface{}) {
	e.log(INFO, format, args...)
}

// Warn 记录警告级别日志
func (e *LogEntry) Warn(format string, args ...interface{}) {
	e.log(WARN, format, args...)
}

// Error 记录错误级别日志
func (e *LogEntry) Error(format string, args ...interface{}) {
	e.log(ERROR, format, args...)
}

// Fatal 记录致命错误级别日志并退出程序
func (e *LogEntry) Fatal(format string, args ...interface{}) {
	e.log(FATAL, format, args...)
}

// 内部日志函数，支持字段
func (e *LogEntry) log(level LogLevel, format string, args ...interface{}) {
	if level < e.logger.level {
		return
	}

	now := time.Now()
	message := fmt.Sprintf(format, args...)
	
	// 获取调用者信息
	_, file, line, ok := runtime.Caller(2)
	caller := "unknown"
	if ok {
		parts := strings.Split(file, "/")
		if len(parts) > 0 {
			caller = fmt.Sprintf("%s:%d", parts[len(parts)-1], line)
		}
	}

	// 构建字段字符串
	var fieldStr string
	if len(e.fields) > 0 {
		var parts []string
		for k, v := range e.fields {
			parts = append(parts, fmt.Sprintf("%s=%v", k, v))
		}
		fieldStr = " [" + strings.Join(parts, ", ") + "]"
	}

	var logLine string
	if e.logger.structured {
		// 结构化日志格式
		logLine = fmt.Sprintf("[%s] %s %s %s - %s%s\n",
			now.Format("2006-01-02 15:04:05.000"),
			levelNames[level],
			e.logger.prefix,
			caller,
			message,
			fieldStr,
		)
	} else {
		// 简单格式
		logLine = fmt.Sprintf("%s [%s] %s%s%s\n",
			now.Format("15:04:05"),
			levelNames[level],
			e.logger.prefix,
			message,
			fieldStr,
		)
	}

	// 添加颜色
	if e.logger.colorized {
		color := levelColors[level]
		reset := "\033[0m"
		logLine = color + logLine + reset
	}

	e.logger.output.Write([]byte(logLine))
	
	// 如果是FATAL级别，退出程序
	if level == FATAL {
		os.Exit(1)
	}
}

// 兼容标准库log的函数
func Print(v ...interface{}) {
	defaultLogger.log(INFO, "%s", fmt.Sprint(v...))
}

func Printf(format string, v ...interface{}) {
	defaultLogger.log(INFO, format, v...)
}

func Println(v ...interface{}) {
	defaultLogger.log(INFO, "%s", fmt.Sprintln(v...))
}

// SetupFileLogging 设置文件日志
func SetupFileLogging(filename string) error {
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return err
	}
	
	// 同时输出到文件和控制台
	multiWriter := io.MultiWriter(os.Stdout, file)
	SetOutput(multiWriter)
	SetColorized(false) // 文件日志不使用颜色
	
	return nil
}

// 为标准库log设置自定义输出
func init() {
	log.SetOutput(defaultLogger.output)
	log.SetFlags(0) // 我们有自己的时间戳格式
}
