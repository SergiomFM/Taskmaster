package taskmaster

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "taskmaster.json")
	if err := os.WriteFile(path, []byte(`{"programs":{"worker":{"command":"worker","args":["--quiet"],"autostart":true}}}`), 0600); err != nil {
		t.Fatal(err)
	}

	config, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	program := config.Programs["worker"]
	if program.Command != "worker" || len(program.Args) != 1 || program.Args[0] != "--quiet" || !program.Autostart {
		t.Fatalf("unexpected program config: %#v", program)
	}
}

func TestLoadConfigRejectsUnknownFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "taskmaster.json")
	if err := os.WriteFile(path, []byte(`{"programs":{"worker":{"command":"worker","unknown":true}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConfig(path); err == nil {
		t.Fatal("expected unknown config field to be rejected")
	}
}

func TestConfigValidateRejectsInvalidPrograms(t *testing.T) {
	tests := []struct {
		name   string
		config Config
	}{
		{name: "empty program set", config: Config{}},
		{name: "empty command", config: Config{Programs: map[string]Program{"worker": {}}}},
		{name: "invalid environment key", config: Config{Programs: map[string]Program{"worker": {
			Command:     "worker",
			Environment: map[string]string{"BAD=KEY": "value"},
		}}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.config.Validate(); err == nil {
				t.Fatal("expected invalid config to be rejected")
			}
		})
	}
}

func TestConfigValidateIncludesProgramNameInError(t *testing.T) {
	config := Config{Programs: map[string]Program{"worker": {Command: " "}}}
	err := config.Validate()
	if err == nil || !strings.Contains(err.Error(), `"worker"`) {
		t.Fatalf("expected error to identify invalid program, got %v", err)
	}
}
