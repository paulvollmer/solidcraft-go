package solidcraft

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/paulvollmer/solidcraft-go/design"
)

const DefaultControlPort = 27878

// LiveSession maintains an authenticated TCP connection to a running SolidCraft desktop instance.
type LiveSession struct {
	addr   string
	token  string
	conn   net.Conn
	reader *bufio.Reader
	mu     sync.Mutex
	nextID atomic.Int64
}

// rpcRequest matches SolidCraft's JSON-lines control channel request envelope.
type rpcRequest struct {
	ID     int64          `json:"id"`
	Method string         `json:"method"`
	Token  string         `json:"token"`
	Params map[string]any `json:"params"`
}

// rpcResponse matches SolidCraft's JSON-lines control channel response envelope.
type rpcResponse struct {
	ID     int64           `json:"id"`
	OK     bool            `json:"ok"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *rpcError) Error() string {
	return fmt.Sprintf("solidcraft [%s]: %s", e.Code, e.Message)
}

// DiscoverControlToken locates and reads the authentication token for the given TCP port.
func DiscoverControlToken(port int) (string, error) {
	if env := strings.TrimSpace(os.Getenv("SOLIDCRAFT_CONTROL_TOKEN")); env != "" {
		return env, nil
	}

	dir, err := controlTokenDir()
	if err != nil {
		return "", err
	}

	tokenPath := filepath.Join(dir, fmt.Sprintf("%d.token", port))
	raw, err := os.ReadFile(tokenPath)
	if err != nil {
		return "", fmt.Errorf("read control token at %s (is SolidCraft running with --control %d?): %w", tokenPath, port, err)
	}
	return strings.TrimSpace(string(raw)), nil
}

func controlTokenDir() (string, error) {
	switch runtime.GOOS {
	case "windows":
		localAppData := os.Getenv("LOCALAPPDATA")
		if localAppData == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			localAppData = filepath.Join(home, "AppData", "Local")
		}
		return filepath.Join(localAppData, "SolidCraft", "control"), nil

	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, "Library", "Application Support", "solidcraft", "control"), nil

	default: // Linux / BSD
		dataHome := os.Getenv("XDG_DATA_HOME")
		if dataHome == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			dataHome = filepath.Join(home, ".local", "share")
		}
		return filepath.Join(dataHome, "solidcraft", "control"), nil
	}
}

// ConnectLive connects to SolidCraft on the default port (27878) using automatic token discovery.
func ConnectLive() (*LiveSession, error) {
	return ConnectLivePort(DefaultControlPort)
}

// ConnectLivePort connects to SolidCraft on a custom local TCP port using automatic token discovery.
func ConnectLivePort(port int) (*LiveSession, error) {
	token, err := DiscoverControlToken(port)
	if err != nil {
		return nil, err
	}

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	conn, err := net.DialTimeout("tcp", addr, 3*time.Second)
	if err != nil {
		return nil, fmt.Errorf("dial solidcraft control socket %s: %w", addr, err)
	}

	return &LiveSession{
		addr:   addr,
		token:  token,
		conn:   conn,
		reader: bufio.NewReader(conn),
	}, nil
}

// Close closes the underlying TCP connection.
func (s *LiveSession) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.conn != nil {
		return s.conn.Close()
	}
	return nil
}

// Call sends a raw RPC method (e.g., "engine.exec", "engine.batch", "engine.describe") and returns the raw JSON result.
func (s *LiveSession) Call(method string, params map[string]any) (json.RawMessage, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if params == nil {
		params = map[string]any{}
	}

	req := rpcRequest{
		ID:     s.nextID.Add(1),
		Method: method,
		Token:  s.token,
		Params: params,
	}

	payload, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}
	payload = append(payload, '\n')

	_ = s.conn.SetDeadline(time.Now().Add(15 * time.Second))
	if _, err := s.conn.Write(payload); err != nil {
		return nil, fmt.Errorf("write request: %w", err)
	}

	line, err := s.reader.ReadBytes('\n')
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var resp rpcResponse
	if err := json.Unmarshal(line, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	if !resp.OK {
		if resp.Error != nil {
			return nil, resp.Error
		}
		return nil, fmt.Errorf("solidcraft: command failed without error payload")
	}
	return resp.Result, nil
}

// Exec executes a single command immediately in the live SolidCraft viewport.
func (s *LiveSession) Exec(cmd string, params map[string]any) (json.RawMessage, error) {
	return s.Call("engine.exec", map[string]any{
		"command":     cmd,
		"params":      params,
		"param_check": "strict",
	})
}

// ExecStruct executes a single strongly-typed command struct immediately in the live viewport.
func (s *LiveSession) ExecStruct(cmd string, paramsStruct any) (json.RawMessage, error) {
	raw, err := json.Marshal(paramsStruct)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	return s.Exec(cmd, m)
}

// PushDesign streams an entire queued Design batch into the live viewport.
// If resetFirst is true, it resets the active document before running the commands.
func (s *LiveSession) PushDesign(d *design.Design, resetFirst bool) (json.RawMessage, error) {
	queued := d.Commands()
	cmds := make([]design.Command, 0, len(queued)+1)
	if resetFirst {
		cmds = append(cmds, design.Command{
			Command: "document.new",
			Params:  map[string]any{},
		})
	}
	cmds = append(cmds, queued...)

	return s.Call("engine.batch", map[string]any{
		"commands":    cmds,
		"param_check": "strict",
	})
}
