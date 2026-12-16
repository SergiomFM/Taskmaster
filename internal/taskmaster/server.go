package taskmaster

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

func Listen(socketPath string) (net.Listener, error) {
	if info, err := os.Lstat(socketPath); err == nil {
		if info.Mode()&os.ModeSocket == 0 {
			return nil, fmt.Errorf("socket path %q exists and is not a socket", socketPath)
		}
		if connection, err := net.DialTimeout("unix", socketPath, 200*time.Millisecond); err == nil {
			connection.Close()
			return nil, fmt.Errorf("socket path %q is already in use", socketPath)
		}
		if err := os.Remove(socketPath); err != nil {
			return nil, fmt.Errorf("remove stale socket: %w", err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("inspect socket path: %w", err)
	}

	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		return nil, fmt.Errorf("listen on socket: %w", err)
	}
	if err := os.Chmod(socketPath, 0600); err != nil {
		listener.Close()
		os.Remove(socketPath)
		return nil, fmt.Errorf("secure socket: %w", err)
	}
	return listener, nil
}

func NewHandler(manager *Manager) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/programs", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		writeJSON(w, http.StatusOK, manager.List())
	})
	mux.HandleFunc("/programs/status", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		status, err := manager.Status(r.URL.Query().Get("name"))
		if err != nil {
			writeManagerError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, status)
	})
	for _, action := range []string{"start", "stop", "restart"} {
		action := action
		mux.HandleFunc("/programs/"+action, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				writeError(w, http.StatusMethodNotAllowed, "method not allowed")
				return
			}
			name := r.URL.Query().Get("name")
			if strings.TrimSpace(name) == "" {
				writeError(w, http.StatusBadRequest, "a program name is required")
				return
			}
			var err error
			switch action {
			case "start":
				err = manager.Start(name)
			case "stop":
				err = manager.Stop(name)
			case "restart":
				err = manager.Restart(name)
			}
			if err != nil {
				writeManagerError(w, err)
				return
			}
			status, err := manager.Status(name)
			if err != nil {
				writeManagerError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, status)
		})
	}
	return mux
}

func writeManagerError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	if strings.HasPrefix(err.Error(), "unknown program") {
		status = http.StatusNotFound
	}
	writeError(w, status, err.Error())
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
