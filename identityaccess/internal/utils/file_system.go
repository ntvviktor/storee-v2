package utils

import (
	"os"

	"gopkg.in/yaml.v3"
)

func LoadYaml(file string, objectPointer any) ([]byte, error) {
	configYaml, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	err = yaml.Unmarshal(configYaml, objectPointer)
	if err != nil {
		return nil, err
	}
	return configYaml, nil
}

func WriteYaml(objectPointer any, path string) error {
	data, err := yaml.Marshal(objectPointer)
	if err != nil {
		return err
	}
	err = os.WriteFile(path, data, os.ModePerm)
	if err != nil {
		panic(err)
	}
	return nil
}
