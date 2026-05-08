package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

type Config struct {
	Server ServerConfig `mapstructure:"server"`
	Sse    SSEConfig    `mapstructure:"sse"`
	Hub    HubConfig    `mapstructure:"hub"`
	Grpc   GrpcConfig   `mapstructure:"grpc"`
}

type ServerConfig struct {
	Addr int `mapstructure:"addr"`
}

type SSEConfig struct {
	HeartbeatSec   int `mapstructure:"heartbeatSec"`
	ClientChanSize int `mapstructure:"clientChanSize"`
}

type HubConfig struct {
	Shards          int  `mapstructure:"shards"`
	DropSlowClient  bool `mapstructure:"dropSlowClient"`
	MaxConnsPerUser int  `mapstructure:"maxConnsPerUser"`
	RingBufSize     int  `mapstructure:"ringBufSize"`
}

type GrpcConfig struct {
	Enabled bool `mapstructure:"enabled"`
}

func Default() *Config {
	return &Config{
		Server: ServerConfig{Addr: 8080},
		Sse:    SSEConfig{HeartbeatSec: 15, ClientChanSize: 64},
		Hub:    HubConfig{Shards: 256, DropSlowClient: true, MaxConnsPerUser: 10, RingBufSize: 64},
		Grpc:   GrpcConfig{Enabled: false},
	}
}

func Load(path string) (*Config, error) {
	configFile, err := findConfigFile(path)
	if err != nil {
		return nil, err
	}

	vip := viper.New()
	vip.SetConfigFile(configFile)
	vip.SetConfigType("yaml")

	if err := vip.ReadInConfig(); err != nil {
		return nil, err
	}

	cfg := Default()
	if err := vip.Unmarshal(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func findConfigFile(path string) (string, error) {
	if path != "" {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path, nil
		}
		return "", fmt.Errorf("config file not found: %s", path)
	}

	if env := os.Getenv("CONFIG_FILE"); env != "" {
		if info, err := os.Stat(env); err == nil && !info.IsDir() {
			return env, nil
		}
	}

	candidates := []string{}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Dir(exe))
	}
	if cwd, err := os.Getwd(); err == nil {
		candidates = append(candidates, cwd)
	}

	for _, start := range candidates {
		for dir := start; ; dir = filepath.Dir(dir) {
			candidate := filepath.Join(dir, "config", "config.yaml")
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				return candidate, nil
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
		}
	}

	return "", fmt.Errorf("config file not found")
}
