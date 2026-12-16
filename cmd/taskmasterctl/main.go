package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

func main() {
	socketPath := flag.String("socket", "taskmaster.sock", "Unix socket path used by taskmasterd")
	flag.Parse()
	if err := run(*socketPath, flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(socketPath string, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: taskmasterctl [-socket path] list|status [program]|start|stop|restart <program>")
	}
	action := args[0]
	if action != "list" && action != "status" && action != "start" && action != "stop" && action != "restart" {
		return fmt.Errorf("unknown command %q", action)
	}
	if action == "list" && len(args) != 1 {
		return fmt.Errorf("usage: taskmasterctl list")
	}
	if action == "status" && len(args) > 2 {
		return fmt.Errorf("usage: taskmasterctl status [program]")
	}
	if action != "list" && action != "status" && len(args) != 2 {
		return fmt.Errorf("usage: taskmasterctl %s <program>", action)
	}
	client := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(ctx, "unix", socketPath)
			},
		},
	}

	endpoint := "programs"
	method := http.MethodGet
	if action == "status" && len(args) == 2 {
		endpoint = "programs/status?name=" + url.QueryEscape(args[1])
	} else if action != "list" && action != "status" {
		endpoint = "programs/" + action + "?name=" + url.QueryEscape(args[1])
		method = http.MethodPost
	}
	request, err := http.NewRequest(method, "http://taskmaster/"+endpoint, nil)
	if err != nil {
		return err
	}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("connect to taskmasterd: %w", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		var result struct {
			Error string `json:"error"`
		}
		if err := json.Unmarshal(body, &result); err == nil && result.Error != "" {
			return fmt.Errorf("%s", result.Error)
		}
		return fmt.Errorf("taskmasterd returned %s", response.Status)
	}

	var statuses []programStatus
	if err := json.Unmarshal(body, &statuses); err == nil && statuses != nil {
		for _, status := range statuses {
			printStatus(status)
		}
		return nil
	}
	var status programStatus
	if err := json.Unmarshal(body, &status); err != nil {
		return fmt.Errorf("decode daemon response: %w", err)
	}
	printStatus(status)
	return nil
}

type programStatus struct {
	Name      string     `json:"name"`
	Command   string     `json:"command"`
	State     string     `json:"state"`
	PID       int        `json:"pid"`
	StartedAt *time.Time `json:"started_at"`
	ExitCode  *int       `json:"exit_code"`
}

func printStatus(status programStatus) {
	details := []string{status.Name, status.State}
	if status.PID != 0 {
		details = append(details, fmt.Sprintf("pid=%d", status.PID))
	}
	if status.ExitCode != nil {
		details = append(details, fmt.Sprintf("exit=%d", *status.ExitCode))
	}
	details = append(details, "command="+status.Command)
	fmt.Println(strings.Join(details, "\t"))
}
