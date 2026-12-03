package ipc

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestIPCRoundTrip(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "kf.sock")
	received := make(chan Message, 1)

	srv, err := StartServer(sock, func(m Message) {
		received <- m
	})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	want := Message{Action: "open", Slug: "corvidae", Path: "/tmp/corvidae"}
	if err := Send(sock, want); err != nil {
		t.Fatal(err)
	}

	select {
	case got := <-received:
		if got != want {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for IPC message")
	}

	// Verify 0600 permissions on Unix socket
	info, err := os.Stat(sock)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("expected socket perms 0600, got %04o", perm)
	}
}

func TestIPCStaleSocketCleanup(t *testing.T) {
	// Use /tmp so the Unix socket path stays under macOS's 104-byte sun_path limit.
	tmpDir, err := os.MkdirTemp("/tmp", "kf-ipc-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	sock := filepath.Join(tmpDir, "nested", "stale.sock")
	if err := os.MkdirAll(filepath.Dir(sock), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sock, []byte("stale"), 0o600); err != nil {
		t.Fatal(err)
	}

	srv, err := StartServer(sock, func(Message) {})
	if err != nil {
		t.Fatalf("expected StartServer to clean stale socket, got %v", err)
	}
	defer srv.Close()
}
