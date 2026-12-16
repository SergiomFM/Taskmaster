package taskmaster

import (
	"os"
	"testing"
)

func TestManagerProcessLifecycle(t *testing.T) {
	manager, err := NewManager(Config{Programs: map[string]Program{
		"worker": {
			Command: os.Args[0],
			Args:    []string{"-test.run=TestTaskmasterHelperProcess"},
			Environment: map[string]string{
				"TASKMASTER_HELPER": "1",
			},
		},
	}})
	if err != nil {
		t.Fatal(err)
	}

	if err := manager.Start("worker"); err != nil {
		t.Fatal(err)
	}
	status, err := manager.Status("worker")
	if err != nil {
		t.Fatal(err)
	}
	if status.State != "running" || status.PID == 0 {
		t.Fatalf("expected running process, got %#v", status)
	}
	if err := manager.Start("worker"); err == nil {
		t.Fatal("expected duplicate start to fail")
	}
	if err := manager.Restart("worker"); err != nil {
		t.Fatal(err)
	}
	if err := manager.Stop("worker"); err != nil {
		t.Fatal(err)
	}
	status, err = manager.Status("worker")
	if err != nil {
		t.Fatal(err)
	}
	if status.State != "stopped" || status.ExitCode == nil {
		t.Fatalf("expected stopped process with exit code, got %#v", status)
	}
	if err := manager.Stop("worker"); err != nil {
		t.Fatalf("stopping an already stopped process should be harmless: %v", err)
	}
}

func TestTaskmasterHelperProcess(t *testing.T) {
	if os.Getenv("TASKMASTER_HELPER") != "1" {
		return
	}
	select {}
}
