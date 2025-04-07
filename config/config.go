package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

// Config represents the root configuration structure
type Config struct {
	Upstream map[string]*UpstreamConfig `mapstructure:"upstream"`
}

func (c *Config) interpolate(env map[string]string) {
	for _, upstream := range c.Upstream {
		upstream.interpolate(env)
	}
}

// UpstreamConfig represents the configuration for an upstream prometheus endpoint
type UpstreamConfig struct {
	URL     string            `mapstructure:"url"`
	Headers map[string]string `mapstructure:"headers"`
}

func (c *UpstreamConfig) interpolate(env map[string]string) {
	for k, v := range env {
		k = fmt.Sprintf("${%s}", k)
		c.URL = strings.ReplaceAll(c.URL, k, v)
		for headerKey, headerValue := range c.Headers {
			c.Headers[headerKey] = strings.ReplaceAll(headerValue, k, v)
		}
	}
}

// LoadConfig reads the configuration from the config file and environment variables
func LoadConfig() (*Config, error) {
	var config Config

	// Unmarshal the config into our struct
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	env := make(map[string]string)
	for _, envVar := range os.Environ() {
		parts := strings.SplitN(envVar, "=", 2)
		if len(parts) == 2 {
			env[parts[0]] = parts[1]
		}
	}
	config.interpolate(env)

	return &config, nil
}
