package taskmaster

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

type Config struct {
	Programs map[string]Program `json:"programs"`
}

type Program struct {
	Command     string            `json:"command"`
	Args        []string          `json:"args,omitempty"`
	Directory   string            `json:"directory,omitempty"`
	Environment map[string]string `json:"environment,omitempty"`
	Autostart   bool              `json:"autostart,omitempty"`
}

func LoadConfig(path string) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("open config: %w", err)
	}
	defer file.Close()

	var config Config
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		return Config{}, fmt.Errorf("decode config: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return Config{}, fmt.Errorf("decode config: expected a single JSON object")
	}
	if err := config.Validate(); err != nil {
		return Config{}, err
	}
	return config, nil
}

func (config Config) Validate() error {
	if len(config.Programs) == 0 {
		return fmt.Errorf("config must define at least one program")
	}
	for name, program := range config.Programs {
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("program name cannot be empty")
		}
		if strings.TrimSpace(program.Command) == "" || strings.ContainsRune(program.Command, '\x00') {
			return fmt.Errorf("program %q must define a valid command", name)
		}
		for key, value := range program.Environment {
			if key == "" || strings.ContainsAny(key, "=\x00") || strings.ContainsRune(value, '\x00') {
				return fmt.Errorf("program %q has an invalid environment entry", name)
			}
		}
	}
	return nil
}
