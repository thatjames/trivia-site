package config

import (
	"io/ioutil"

	"gopkg.in/yaml.v3"
)

type InstanceConfig struct {
	Address string `yaml:"address"`
}

var Config *InstanceConfig

func LoadConfig(path string) error {
	f, err := ioutil.ReadFile(path)
	if err != nil {
		return err
	}
	err = yaml.Unmarshal(f, &Config)
	if err != nil {
		return err
	}
	return nil
}
