package taskmaster

import (
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestListenSecuresSocketAndPreservesActiveListener(t *testing.T) {
	socketPath := filepath.Join(t.TempDir(), "taskmaster.sock")
	listener, err := Listen(socketPath)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	defer os.Remove(socketPath)

	info, err := os.Stat(socketPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("expected socket permissions 0600, got %04o", info.Mode().Perm())
	}
	if _, err := Listen(socketPath); err == nil {
		t.Fatal("expected second listener to report the active socket")
	}
	connection, err := net.Dial("unix", socketPath)
	if err != nil {
		t.Fatalf("active socket was removed: %v", err)
	}
	connection.Close()
}
