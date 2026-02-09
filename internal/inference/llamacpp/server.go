// Package llamacpp provides an inference backend using llama.cpp server.
package llamacpp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/smorand/smoaicli/internal/logging"
)

// Config holds the llama.cpp server configuration.
type Config struct {
	ModelPath      string
	ContextSize    int
	GPULayers      int
	ServerPath     string
	Host           string
	Port           int
	StartTimeout   time.Duration
	RequestTimeout time.Duration
	BatchSize      int
	Threads        int
	LogDir         string // Directory for llama.cpp logs
	SessionID      string // Session ID for log file naming
}

// Server manages the llama.cpp server subprocess.
type Server struct {
	cfg     *Config
	logger  *logging.Logger
	cmd     *exec.Cmd
	mu      sync.Mutex
	ready   bool
	logFile *os.File // Log file for llama.cpp output
}

// NewServer creates a new llama.cpp server manager.
func NewServer(cfg *Config, logger *logging.Logger) *Server {
	return &Server{
		cfg:    cfg,
		logger: logger.WithComponent("llamacpp-server"),
	}
}

// Start starts the llama.cpp server subprocess.
func (s *Server) Start(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cmd != nil {
		return fmt.Errorf("server already running")
	}

	// Build command arguments
	args := s.buildArgs()

	s.logger.Debug().Strs("args", args).Msg("Starting llama.cpp server")

	s.cmd = exec.CommandContext(ctx, s.cfg.ServerPath, args...)

	// Redirect stdout/stderr to log file if LogDir is configured
	if s.cfg.LogDir != "" {
		if err := os.MkdirAll(s.cfg.LogDir, 0o755); err != nil {
			return fmt.Errorf("failed to create log directory: %w", err)
		}

		logFileName := "llama.log"
		if s.cfg.SessionID != "" {
			logFileName = fmt.Sprintf("%s-llama.log", s.cfg.SessionID)
		}
		logPath := filepath.Join(s.cfg.LogDir, logFileName)

		logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			return fmt.Errorf("failed to create llama.cpp log file: %w", err)
		}
		s.logFile = logFile
		s.cmd.Stdout = logFile
		s.cmd.Stderr = logFile
		s.logger.Debug().Str("log_file", logPath).Msg("Redirecting llama.cpp output to log file")
	} else {
		// Discard output if no log directory configured
		s.cmd.Stdout = nil
		s.cmd.Stderr = nil
	}

	if err := s.cmd.Start(); err != nil {
		if s.logFile != nil {
			_ = s.logFile.Close()
		}
		return fmt.Errorf("failed to start server: %w", err)
	}

	// Wait for server to be ready
	if err := s.waitForReady(ctx); err != nil {
		_ = s.Stop(ctx)
		return err
	}

	s.ready = true
	s.logger.Info().Int("pid", s.cmd.Process.Pid).Msg("Server started")

	return nil
}

// Stop stops the llama.cpp server.
func (s *Server) Stop(_ context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cmd == nil || s.cmd.Process == nil {
		s.cmd = nil
		s.ready = false
		s.closeLogFile()
		return nil
	}

	pid := s.cmd.Process.Pid
	s.logger.Debug().Int("pid", pid).Msg("Stopping server")

	// Send interrupt signal for graceful shutdown
	if err := s.cmd.Process.Signal(os.Interrupt); err != nil {
		s.logger.Warn().Err(err).Msg("Failed to send interrupt, killing process")
		_ = s.cmd.Process.Kill()
	}

	// Wait for process to exit with a timeout
	done := make(chan error, 1)
	go func() {
		done <- s.cmd.Wait()
	}()

	select {
	case <-time.After(5 * time.Second):
		s.logger.Warn().Int("pid", pid).Msg("Server did not stop within 5s, force killing")
		_ = s.cmd.Process.Kill()
		// Wait for kill to complete
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			s.logger.Error().Int("pid", pid).Msg("Server did not respond to kill signal")
		}
	case err := <-done:
		if err != nil {
			s.logger.Debug().Err(err).Msg("Server exited with error")
		} else {
			s.logger.Info().Int("pid", pid).Msg("Server stopped gracefully")
		}
	}

	s.cmd = nil
	s.ready = false
	s.closeLogFile()
	return nil
}

// closeLogFile closes the log file if open.
func (s *Server) closeLogFile() {
	if s.logFile != nil {
		_ = s.logFile.Close()
		s.logFile = nil
	}
}

// IsReady returns true if the server is ready to accept requests.
func (s *Server) IsReady() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ready
}

// URL returns the server URL.
func (s *Server) URL() string {
	return fmt.Sprintf("http://%s:%d", s.cfg.Host, s.cfg.Port)
}

// buildArgs builds the command line arguments for the server.
func (s *Server) buildArgs() []string {
	args := []string{
		"--host", s.cfg.Host,
		"--port", fmt.Sprintf("%d", s.cfg.Port),
	}

	if s.cfg.ModelPath != "" {
		args = append(args, "--model", s.cfg.ModelPath)
	}

	if s.cfg.ContextSize > 0 {
		args = append(args, "--ctx-size", fmt.Sprintf("%d", s.cfg.ContextSize))
	}

	if s.cfg.GPULayers >= 0 {
		args = append(args, "--n-gpu-layers", fmt.Sprintf("%d", s.cfg.GPULayers))
	}

	if s.cfg.BatchSize > 0 {
		args = append(args, "--batch-size", fmt.Sprintf("%d", s.cfg.BatchSize))
	}

	if s.cfg.Threads > 0 {
		args = append(args, "--threads", fmt.Sprintf("%d", s.cfg.Threads))
	}

	return args
}

// waitForReady waits for the server to be ready.
func (s *Server) waitForReady(ctx context.Context) error {
	timeout := s.cfg.StartTimeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	deadline := time.Now().Add(timeout)
	healthURL := fmt.Sprintf("%s/health", s.URL())

	s.logger.Debug().Str("url", healthURL).Dur("timeout", timeout).Msg("Starting health check")

	client := &http.Client{Timeout: 2 * time.Second}
	attempt := 0

	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			s.logger.Debug().Msg("Health check cancelled by context")
			return ctx.Err()
		default:
		}

		attempt++
		req, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, healthURL, nil)
		if reqErr != nil {
			return fmt.Errorf("failed to create health check request: %w", reqErr)
		}
		resp, err := client.Do(req)
		if err != nil {
			s.logger.Debug().Int("attempt", attempt).Err(err).Msg("Health check request failed")
		} else {
			// Read the response body to check if model is fully loaded
			body, readErr := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if readErr == nil && resp.StatusCode == http.StatusOK {
				// llama.cpp health endpoint returns {"status":"ok"} when fully ready
				// and {"status":"loading model"} while loading
				var health struct {
					Status string `json:"status"`
				}
				if json.Unmarshal(body, &health) == nil {
					s.logger.Debug().Int("attempt", attempt).Str("status", health.Status).Msg("Health check response")
					if health.Status == "ok" {
						s.logger.Info().Int("attempts", attempt).Msg("Server is ready")
						return nil
					}
				}
			} else {
				s.logger.Debug().Int("attempt", attempt).Int("status_code", resp.StatusCode).Msg("Health check non-OK response")
			}
		}

		time.Sleep(500 * time.Millisecond)
	}

	return fmt.Errorf("server failed to become ready within %v", timeout)
}
