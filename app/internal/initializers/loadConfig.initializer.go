package initializers

import (
	"os"
	"websockettest/internal/utils"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Field   FieldConfig `yaml:"field"`
	Timeout int64       `yaml:"timeout"`
}

type FieldConfig struct {
	SizeX int `yaml:"size_x"`
	SizeY int `yaml:"size_y"`
}

var ConfigData Config

func LoadConfig() (*Config, error) {
	data, err := os.ReadFile(utils.GetPath("config.yaml"))
	if err != nil {
		return nil, err
	}

	err = yaml.Unmarshal(data, &ConfigData)
	return &ConfigData, err
}
