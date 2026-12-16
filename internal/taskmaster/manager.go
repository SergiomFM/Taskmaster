package taskmaster

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"sync"
	"time"
)

type Status struct {
	Name      string     `json:"name"`
	Command   string     `json:"command"`
	State     string     `json:"state"`
	PID       int        `json:"pid,omitempty"`
	StartedAt *time.Time `json:"started_at,omitempty"`
	ExitCode  *int       `json:"exit_code,omitempty"`
}

type managedProcess struct {
	command   *exec.Cmd
	startedAt time.Time
	done      chan struct{}
}

type Manager struct {
	mu       sync.Mutex
	programs map[string]Program
	running  map[string]*managedProcess
}

func NewManager(config Config) (*Manager, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}
	programs := make(map[string]Program, len(config.Programs))
	for name, program := range config.Programs {
		programs[name] = program
	}
	return &Manager{
		programs: programs,
		running:  make(map[string]*managedProcess),
	}, nil
}

func (manager *Manager) Start(name string) error {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	return manager.startLocked(name)
}

func (manager *Manager) startLocked(name string) error {
	program, ok := manager.programs[name]
	if !ok {
		return fmt.Errorf("unknown program %q", name)
	}
	if process := manager.running[name]; process != nil && !isDone(process) {
		return fmt.Errorf("program %q is already running", name)
	}

	command := exec.Command(program.Command, program.Args...)
	command.Dir = program.Directory
	command.Env = environment(program.Environment)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Start(); err != nil {
		return fmt.Errorf("start program %q: %w", name, err)
	}

	process := &managedProcess{
		command:   command,
		startedAt: time.Now(),
		done:      make(chan struct{}),
	}
	manager.running[name] = process
	go func() {
		_ = command.Wait()
		close(process.done)
	}()
	return nil
}

func (manager *Manager) Stop(name string) error {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	return manager.stopLocked(name)
}

func (manager *Manager) stopLocked(name string) error {
	if _, ok := manager.programs[name]; !ok {
		return fmt.Errorf("unknown program %q", name)
	}
	process := manager.running[name]
	if process == nil || isDone(process) {
		return nil
	}
	if err := process.command.Process.Kill(); err != nil {
		if !errors.Is(err, os.ErrProcessDone) && !isDone(process) {
			return fmt.Errorf("stop program %q: %w", name, err)
		}
	}
	<-process.done
	return nil
}

func (manager *Manager) Restart(name string) error {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	if err := manager.stopLocked(name); err != nil {
		return err
	}
	return manager.startLocked(name)
}

func (manager *Manager) StopAll() error {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	names := make([]string, 0, len(manager.programs))
	for name := range manager.programs {
		names = append(names, name)
	}
	sort.Strings(names)
	var firstErr error
	for _, name := range names {
		if err := manager.stopLocked(name); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (manager *Manager) Status(name string) (Status, error) {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	if _, ok := manager.programs[name]; !ok {
		return Status{}, fmt.Errorf("unknown program %q", name)
	}
	return manager.statusLocked(name), nil
}

func (manager *Manager) List() []Status {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	names := make([]string, 0, len(manager.programs))
	for name := range manager.programs {
		names = append(names, name)
	}
	sort.Strings(names)
	statuses := make([]Status, 0, len(names))
	for _, name := range names {
		statuses = append(statuses, manager.statusLocked(name))
	}
	return statuses
}

func (manager *Manager) statusLocked(name string) Status {
	status := Status{
		Name:    name,
		Command: manager.programs[name].Command,
		State:   "stopped",
	}
	process := manager.running[name]
	if process == nil {
		return status
	}
	status.StartedAt = &process.startedAt
	if !isDone(process) {
		status.State = "running"
		status.PID = process.command.Process.Pid
		return status
	}
	exitCode := process.command.ProcessState.ExitCode()
	status.ExitCode = &exitCode
	return status
}

func isDone(process *managedProcess) bool {
	select {
	case <-process.done:
		return true
	default:
		return false
	}
}

func environment(overrides map[string]string) []string {
	values := make(map[string]string)
	for _, item := range os.Environ() {
		for i := 0; i < len(item); i++ {
			if item[i] == '=' {
				values[item[:i]] = item[i+1:]
				break
			}
		}
	}
	for key, value := range overrides {
		values[key] = value
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	env := make([]string, 0, len(keys))
	for _, key := range keys {
		env = append(env, key+"="+values[key])
	}
	return env
}
