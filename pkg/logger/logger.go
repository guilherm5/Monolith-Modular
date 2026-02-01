package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Log *zap.Logger

// Initialize inicializa o logger global
func Initialize(mode string) error {
	var config zap.Config

	if mode == "production" {
		// Produção: JSON estruturado, sem stacktraces desnecessários
		config = zap.NewProductionConfig()
		config.EncoderConfig.TimeKey = "timestamp"
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	} else {
		// Desenvolvimento: colorido, human-readable
		config = zap.NewDevelopmentConfig()
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	}

	// Configurações comuns
	config.OutputPaths = []string{"stdout"}
	config.ErrorOutputPaths = []string{"stderr"}

	logger, err := config.Build(
		zap.AddCallerSkip(1), // Para mostrar o caller correto
		zap.AddStacktrace(zapcore.ErrorLevel), // Stacktrace apenas em erros
	)
	if err != nil {
		return err
	}

	Log = logger
	return nil
}

// Sync faz flush dos logs pendentes
func Sync() {
	if Log != nil {
		_ = Log.Sync()
	}
}

// Info loga mensagem informativa
func Info(msg string, fields ...zap.Field) {
	Log.Info(msg, fields...)
}

// Debug loga mensagem de debug
func Debug(msg string, fields ...zap.Field) {
	Log.Debug(msg, fields...)
}

// Warn loga mensagem de warning
func Warn(msg string, fields ...zap.Field) {
	Log.Warn(msg, fields...)
}

// Error loga mensagem de erro
func Error(msg string, fields ...zap.Field) {
	Log.Error(msg, fields...)
}

// Fatal loga erro e encerra a aplicação
func Fatal(msg string, fields ...zap.Field) {
	Log.Fatal(msg, fields...)
	os.Exit(1)
}

// With cria um logger com campos contextuais
func With(fields ...zap.Field) *zap.Logger {
	return Log.With(fields...)
}

