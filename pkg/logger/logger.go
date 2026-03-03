package logger

import (
	"os"
	"strings"

	"github.com/google/uuid"
	"github.com/onboard-project1/internal/configs"
	"github.com/rs/zerolog"
)

var Log zerolog.Logger

func Init(cfg *configs.Logger) {
	parsedLevel, err := zerolog.ParseLevel(strings.ToLower(cfg.Level))
	if err != nil {
		parsedLevel = zerolog.InfoLevel
	}

	zerolog.SetGlobalLevel(parsedLevel)
	output := zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: "15:04:05",
	}

	output.FormatLevel = func(i interface{}) string {
		level := strings.ToUpper(i.(string))
		switch level {
		case "INFO":
			return "\033[32mINF\033[0m"
		case "DEBUG":
			return "\033[36mDBG\033[0m"
		case "WARN":
			return "\033[33mWRN\033[0m"
		default:
			return level
		}
	}

	output.FormatFieldName = func(i interface{}) string {
		return i.(string) + "="
	}

	Log = zerolog.New(output).
		Level(zerolog.DebugLevel).
		With().
		Timestamp().
		Logger()
}

func WithTrace() zerolog.Logger {
	return Log.With().
		Str("trace_id", uuid.New().String()).
		Logger()
}
