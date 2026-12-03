package shared

import (
	"os"
	"runtime"
	"strings"

	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"

	"go.uber.org/zap"
)

var log *MyLogger
var LoggerExternal *MyLogger

type Logger interface {
	Debug(msg string, keyvals ...interface{})
	Info(msg string, keyvals ...interface{})
	Error(msg string, keyvals ...interface{})
	Warn(msg string, keyvals ...interface{})

	// With(keyvals ...interface{}) Logger
}

type MyLogger struct {
	logger *zap.Logger
}

func NewMyLogger(Logger *zap.Logger) *MyLogger {
	return &MyLogger{logger: Logger}
}

// level follows LOG_LEVEL like the app logger (debug|info|warn|error, default info).
// It used to be fixed at debug, so plugins logged every SQL statement.
var level = zap.NewAtomicLevelAt(parseLevel(os.Getenv("LOG_LEVEL")))

func parseLevel(value string) zapcore.Level {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "debug":
		return zap.DebugLevel
	case "warn", "warning":
		return zap.WarnLevel
	case "error":
		return zap.ErrorLevel
	default:
		return zap.InfoLevel
	}
}

func init() {
	config := zap.NewProductionEncoderConfig()

	config.TimeKey = "at"
	config.EncodeTime = zapcore.ISO8601TimeEncoder

	// Stdout always; the rotating logs.log file only outside containers, where
	// the non-root image user cannot write to the working directory.
	cores := []zapcore.Core{
		zapcore.NewCore(zapcore.NewJSONEncoder(config), zapcore.AddSync(os.Stdout), level),
	}
	if !inContainer() {
		w := zapcore.AddSync(&lumberjack.Logger{
			Filename:   "logs.log",
			MaxSize:    10, // megabytes
			MaxBackups: 3,
			MaxAge:     28, // days
		})
		cores = append(cores, zapcore.NewCore(zapcore.NewJSONEncoder(config), w, level))
	}
	coreCombined := zapcore.NewTee(cores...)

	logger := zap.New(coreCombined)

	log = NewMyLogger(logger)
	LoggerExternal = log

}

func inContainer() bool {
	for _, marker := range []string{"/.dockerenv", "/var/run/secrets/kubernetes.io"} {
		if _, err := os.Stat(marker); err == nil {
			return true
		}
	}
	return false
}

func (s *MyLogger) Debug(msg string, vals ...interface{}) {

	sugar := s.logger.Sugar()
	// Same as Debugw: passing vals as one slice glued them to the message.
	sugar.Debugw(msg, vals...)
}
func (s *MyLogger) Debugw(msg string, vals ...interface{}) {

	sugar := s.logger.Sugar()
	sugar.Debugw(msg, vals...)
}
func (s *MyLogger) Info(msg string, vals ...interface{}) {

	sugar := s.logger.Sugar()
	// Same as Infow: passing vals as one slice glued them to the message.
	sugar.Infow(msg, vals...)
}
func (s *MyLogger) Infow(msg string, vals ...interface{}) {

	sugar := s.logger.Sugar()
	sugar.Infow(msg, vals...)
}
func (s *MyLogger) Error(msg string, vals ...interface{}) {

	sugar := s.logger.Sugar()
	// Same as Errorw: passing vals as one slice glued them to the message.
	sugar.Errorw(msg, vals...)
}
func (s *MyLogger) Errorw(msg string, vals ...interface{}) {

	sugar := s.logger.Sugar()
	sugar.Errorw(msg, vals...)
}
func (s *MyLogger) Warn(msg string, vals ...interface{}) {

	sugar := s.logger.Sugar()
	// Same as Warnw: passing vals as one slice glued them to the message.
	sugar.Warnw(msg, vals...)
}
func (s *MyLogger) Warnw(msg string, vals ...interface{}) {

	sugar := s.logger.Sugar()
	sugar.Warnw(msg, vals...)
}
func GetRunnerFields() []interface{} {

	_, file, line, _ := runtime.Caller(2)

	return []interface{}{
		"file", file,
		"fileLine", line,
	}

}

func GetContextFields(context RequestContext) []interface{} {

	return []interface{}{
		"userId", context.UserId,
		"userGroupId", context.UserGroupId,
		"organizationId", context.OrganizationId,
		"hostName", context.HostName,
		"userName", context.UserName,
		"userIp", context.UserIp,
		"accessedPath", context.AccessedPath,
		"accessedMethod", context.AccessedMethod,
	}

}

// Contextual info
func InfoCw(context RequestContext, msg string, vals ...interface{}) {
	vals = append(vals, GetContextFields(context)...)
	vals = append(vals, GetRunnerFields()...)
	log.Infow(msg, vals...)
}
func Info(msg string, vals ...interface{}) {
	log.Info(msg, vals...)
}
func Infow(msg string, vals ...interface{}) {
	vals = append(vals, GetRunnerFields()...)
	log.Infow(msg, vals...)
}

// Contextual debug
func DebugCw(context RequestContext, msg string, vals ...interface{}) {
	vals = append(vals, GetContextFields(context)...)
	vals = append(vals, GetRunnerFields()...)
	log.Debugw(msg, vals...)
}
func Debug(msg string, vals ...interface{}) {
	log.Debug(msg, vals...)
}
func Debugw(msg string, vals ...interface{}) {
	vals = append(vals, GetRunnerFields()...)
	log.Debugw(msg, vals...)
}

// Contextual error
func ErrorCw(context RequestContext, msg string, vals ...interface{}) {
	vals = append(vals, GetContextFields(context)...)
	vals = append(vals, GetRunnerFields()...)
	log.Errorw(msg, vals...)
}
func Error(msg string, vals ...interface{}) {
	log.Error(msg, vals...)
}
func Errorw(msg string, vals ...interface{}) {
	vals = append(vals, GetRunnerFields()...)
	log.Errorw(msg, vals...)
}

// Contextual warn
func WarnCw(context RequestContext, msg string, vals ...interface{}) {
	vals = append(vals, GetContextFields(context)...)
	vals = append(vals, GetRunnerFields()...)
	log.Warnw(msg, vals...)
}
func Warn(msg string, vals ...interface{}) {
	log.Warn(msg, vals...)
}
func Warnw(msg string, vals ...interface{}) {
	vals = append(vals, GetRunnerFields()...)
	log.Warnw(msg, vals...)
}
