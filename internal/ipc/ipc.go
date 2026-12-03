package ipc

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// maxUnixSocketPathLen stays safely under macOS's 104-byte sockaddr_un.sun_path limit.
	maxUnixSocketPathLen = 95
	maxConcurrentConns   = 16
)

// Message is sent from the kf CLI or deep-link handler to the running Kingfisher app.
type Message struct {
	Action string `json:"action"` // "focus" | "open"
	Path   string `json:"path,omitempty"`
	Slug   string `json:"slug,omitempty"`
}

// SocketPath returns the Unix domain socket path for single-instance IPC.
// Prefers a user-private directory (0700) unless KINGFISHER_SOCKET is set or
// the resulting path would exceed macOS's sockaddr_un length limit.
func SocketPath() string {
	if custom := strings.TrimSpace(os.Getenv("KINGFISHER_SOCKET")); custom != "" {
		return custom
	}
	if cfgDir, err := os.UserConfigDir(); err == nil && cfgDir != "" {
		candidate := filepath.Join(cfgDir, "kingfisher", "kingfisher.sock")
		if len(candidate) <= maxUnixSocketPathLen {
			return candidate
		}
	}
	return filepath.Join(os.TempDir(), "kingfisher.sock")
}

// Server listens on a Unix domain socket and dispatches incoming Messages.
type Server struct {
	socketPath string
	ln         net.Listener
	handler    func(Message)
	sem        chan struct{}
}

// StartServer binds the Unix socket (cleaning up stale sockets) and begins serving.
func StartServer(socketPath string, handler func(Message)) (*Server, error) {
	if dir := filepath.Dir(socketPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, fmt.Errorf("create socket dir %s: %w", dir, err)
		}
	}

	// If a socket file exists, check whether an active server is listening
	if _, err := os.Stat(socketPath); err == nil {
		conn, dialErr := net.DialTimeout("unix", socketPath, 150*time.Millisecond)
		if dialErr == nil {
			_ = conn.Close()
			return nil, fmt.Errorf("another Kingfisher instance is already listening on %s", socketPath)
		}
		// Stale socket file — safe to remove
		_ = os.Remove(socketPath)
	}

	ln, err := net.Listen("unix", socketPath)
	if err != nil {
		return nil, fmt.Errorf("listen unix %s: %w", socketPath, err)
	}
	if err := os.Chmod(socketPath, 0o600); err != nil {
		_ = ln.Close()
		_ = os.Remove(socketPath)
		return nil, fmt.Errorf("chmod unix socket %s: %w", socketPath, err)
	}

	s := &Server{
		socketPath: socketPath,
		ln:         ln,
		handler:    handler,
		sem:        make(chan struct{}, maxConcurrentConns),
	}
	go s.acceptLoop()
	return s, nil
}

func (s *Server) acceptLoop() {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			return
		}
		select {
		case s.sem <- struct{}{}:
			go func(c net.Conn) {
				defer func() { <-s.sem }()
				s.handleConn(c)
			}(conn)
		default:
			_ = conn.Close()
		}
	}
}

func (s *Server) handleConn(conn net.Conn) {
	defer conn.Close()
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	scanner := bufio.NewScanner(conn)
	if scanner.Scan() {
		var msg Message
		if err := json.Unmarshal(scanner.Bytes(), &msg); err != nil {
			log.Printf("ipc: ignoring malformed message: %v", err)
			return
		}
		if s.handler != nil {
			s.handler(msg)
		}
	}
}

// Close shuts down the IPC server and removes the socket file.
func (s *Server) Close() error {
	err := s.ln.Close()
	_ = os.Remove(s.socketPath)
	return err
}

// Send delivers a Message to a running Kingfisher instance.
func Send(socketPath string, msg Message) error {
	conn, err := net.DialTimeout("unix", socketPath, 300*time.Millisecond)
	if err != nil {
		return err
	}
	defer conn.Close()

	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	_ = conn.SetWriteDeadline(time.Now().Add(1 * time.Second))
	_, err = conn.Write(data)
	return err
}
