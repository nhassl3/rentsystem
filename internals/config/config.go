package config

import (
	"errors"
	"flag"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

var configPath string

func init() {
	flag.StringVar(&configPath, "config_path", "", "Path to config file")
}

type Config struct {
	EnvLevel    int           `yaml:"env_level" end-default:"4"`
	StoragePath string        `yaml:"storage_path" env-required:"true"`
	Timeout     time.Duration `yaml:"timeout" env-default:"4s"`
	GRPC        GRPC          `yaml:"grpc"`
	HTTP        HTTP          `yaml:"http"`
}

type GRPC struct {
	Host string `yaml:"host" env-default:"0.0.0.0"`
	Port int    `yaml:"port" env-default:"44044"`
}

type HTTP struct {
	Host string `yaml:"host" env-default:"127.0.0.1"`
	Port int    `yaml:"port" env-default:"8080"`
}

func MustLoadByString(path string) *Config {
	var cfg Config

	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		panic(err)
	}

	return &cfg
}

func MustLoad() *Config {
	flag.Parse()

	if err := fetchConfigPath(); err != nil {
		panic(err)
	}

	return MustLoadByString(configPath)
}

func fetchConfigPath() error {
	flag.Parse()

	if configPath == "" {
		configPath = os.Getenv("CONFIG_PATH")
		if configPath == "" {
			return errors.New("config path is required")
		}
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return errors.New("config path does not exist")
	}

	return nil
}
