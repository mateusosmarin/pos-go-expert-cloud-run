package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	HTTP       HTTP       `mapstructure:"http"`
	ViaCEP     ViaCEP     `mapstructure:"via_cep"`
	Nominatim  Nominatim  `mapstructure:"nominatim"`
	WeatherAPI WeatherAPI `mapstructure:"weather_api"`
}

type HTTP struct {
	Port int `mapstructure:"port"`
}

type ViaCEP struct {
	BaseURL string `mapstructure:"base_url"`
}

type Nominatim struct {
	BaseURL string `mapstructure:"base_url"`
}

type WeatherAPI struct {
	BaseURL string `mapstructure:"base_url"`
	Key     string `mapstructure:"key"`
}

func Load() (Config, error) {
	var cfg Config

	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	keys := []string{
		"http.port",
		"via_cep.base_url",
		"nominatim.base_url",
		"weather_api.base_url",
		"weather_api.key",
	}

	for _, key := range keys {
		if err := viper.BindEnv(key); err != nil {
			return Config{}, fmt.Errorf("bind environment variable %s: %w", key, err)
		}
	}

	if err := viper.Unmarshal(&cfg); err != nil {
		return Config{}, fmt.Errorf("unmarshal config: %w", err)
	}

	return cfg, nil
}
