package provider

import (
	"zaplio/shared/pkg/logger"
	"whatsapp-api/util"
)

type ILogger = logger.ILogger
type LogType = logger.LogType

const (
	AppLog      = logger.AppLog
	MongoLog    = logger.MongoLog
	PostgresLog = logger.PostgresLog
)

func NewLogger() ILogger {
	return logger.NewLogger(logger.LoggerConfig{
		Dir:        util.Configuration.Logger.Dir,
		FileName:   util.Configuration.Logger.FileName,
		MaxBackups: util.Configuration.Logger.MaxBackups,
		MaxSize:    util.Configuration.Logger.MaxSize,
		MaxAge:     util.Configuration.Logger.MaxAge,
		Compress:   util.Configuration.Logger.Compress,
		LocalTime:  util.Configuration.Logger.LocalTime,
		Level:      util.Configuration.Logger.Level,
	})
}

func InitLogDir() {
	logger.InitLogDir(logger.LoggerConfig{
		Dir: util.Configuration.Logger.Dir,
	})
}
