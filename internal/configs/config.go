package configs

import (
	"log"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

type Connection struct {
	Host string
	Port int
}

type Database struct {
	Host            string        `mapstructure:"postgres_host"`
	Port            int           `mapstructure:"postgres_port"`
	User            string        `mapstructure:"postgres_username"`
	Password        string        `mapstructure:"postgres_password"`
	SSLMode         string        `mapstructure:"postgres_sslmode"`
	DBName          string        `mapstructure:"postgres_dbname"`
	MaxOpenConns    int           `mapstructure:"postgres_max_conns"`
	MaxIdleConns    int           `mapstructure:"postgres_min_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"postgres_max_timelife"`
}

type Logger struct {
	Level  string
	Format string
}

type Config struct {
	Connection
	Database
	Logger
}

var cfg Config

func LoadConfig() (*Config, error) {
	viper.SetConfigName("local")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("configs/yaml")

	err := viper.ReadInConfig()
	if err != nil {
		return nil, err
	}

	err = viper.Unmarshal(&cfg)
	if err != nil {
		return nil, err
	}

	viper.WatchConfig()
	viper.OnConfigChange(func(e fsnotify.Event) {
		log.Println("Config file changed:", e.Name)

		err := viper.Unmarshal(&cfg)
		if err != nil {
			log.Println("Error reloading config:", err)
			return
		}

		log.Println("Config reloaded successfully")
	})
	return &cfg, nil
}
