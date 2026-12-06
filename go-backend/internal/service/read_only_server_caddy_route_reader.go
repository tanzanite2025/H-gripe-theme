package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

var ErrReadOnlyServerCaddyRouteNotConfigured = errors.New("server Caddy route reader is not configured")
var ErrReadOnlyServerCaddyRouteInvalidConfig = errors.New("server Caddy route reader configuration is invalid")

const (
	readOnlyServerCaddySSHHostEnv       = "OPS_DOMAIN_READONLY_SSH_HOST"
	readOnlyServerCaddySSHPortEnv       = "OPS_DOMAIN_READONLY_SSH_PORT"
	readOnlyServerCaddySSHUserEnv       = "OPS_DOMAIN_READONLY_SSH_USER"
	readOnlyServerCaddySSHPrivateKeyEnv = "OPS_DOMAIN_READONLY_SSH_PRIVATE_KEY_PATH"
	readOnlyServerCaddySSHKnownHostsEnv = "OPS_DOMAIN_READONLY_SSH_KNOWN_HOSTS_PATH"
	readOnlyServerCaddySSHWorkdirEnv    = "OPS_DOMAIN_READONLY_SSH_WORKDIR"
	readOnlyServerCaddySSHTimeoutEnv    = "OPS_DOMAIN_READONLY_SSH_TIMEOUT_SECONDS"
	readOnlyServerCaddyDefaultSSHPort   = 22
	readOnlyServerCaddyDefaultTimeout   = 20 * time.Second
	readOnlyServerCaddyMaxOutputBytes   = 256 * 1024
	readOnlyServerCaddyErrorOutputBytes = 8 * 1024
)

const (
	legacyReadOnlyServerCaddySSHHostEnv       = "OPS_DEPLOY_ROLLBACK_SSH_HOST"
	legacyReadOnlyServerCaddySSHPortEnv       = "OPS_DEPLOY_ROLLBACK_SSH_PORT"
	legacyReadOnlyServerCaddySSHUserEnv       = "OPS_DEPLOY_ROLLBACK_SSH_USER"
	legacyReadOnlyServerCaddySSHPrivateKeyEnv = "OPS_DEPLOY_ROLLBACK_SSH_PRIVATE_KEY_PATH"
	legacyReadOnlyServerCaddySSHKnownHostsEnv = "OPS_DEPLOY_ROLLBACK_SSH_KNOWN_HOSTS_PATH"
	legacyReadOnlyServerCaddySSHWorkdirEnv    = "OPS_DEPLOY_ROLLBACK_SSH_WORKDIR"
	legacyReadOnlyServerCaddySSHTimeoutEnv    = "OPS_DEPLOY_ROLLBACK_SSH_TIMEOUT_SECONDS"
)

const readOnlyServerCaddyRoutePythonScript = `from pathlib import Path

values = {}
production_env = Path("deployment/production.env")
if not production_env.is_file():
    raise SystemExit("server production environment file was not found")

for raw_line in production_env.read_text(encoding="utf-8").splitlines():
    key, separator, value = raw_line.partition("=")
    if not separator:
        continue
    key = key.strip()
    if key in {"OPS_EDGE_CONFIG_ENVIRONMENT", "EDGE_GATEWAY_ROUTE_FILE"}:
        values[key] = value.strip().strip('"').strip("'")

if values.get("OPS_EDGE_CONFIG_ENVIRONMENT") != "production":
    raise SystemExit("server edge configuration is not marked as production")

route_path = Path(values.get("EDGE_GATEWAY_ROUTE_FILE", ""))
if not route_path.is_absolute() or route_path.name != "commerce-platform.caddy" or ".." in route_path.parts:
    raise SystemExit("server edge route path is missing or invalid")
if not route_path.is_file():
    raise SystemExit("configured server Caddy route file was not found")

route_content = route_path.read_text(encoding="utf-8")
if not route_content.strip():
    raise SystemExit("configured server Caddy route file is empty")
print(route_content, end="")
`

type ReadOnlyServerCaddyRouteReader struct {
	config             readOnlyServerCaddyRouteSSHConfiguration
	configurationError error
	dial               func(context.Context, string, string) (net.Conn, error)
	readFile           func(string) ([]byte, error)
}

type readOnlyServerCaddyRouteSSHConfiguration struct {
	Host           string
	Port           int
	User           string
	PrivateKeyPath string
	KnownHostsPath string
	Workdir        string
	Timeout        time.Duration
	MaxOutputBytes int
}

func NewReadOnlyServerCaddyRouteReaderFromEnvironment() *ReadOnlyServerCaddyRouteReader {
	config, err := loadReadOnlyServerCaddyRouteSSHConfigurationFromEnvironment()
	return &ReadOnlyServerCaddyRouteReader{
		config:             config,
		configurationError: err,
		dial:               (&net.Dialer{}).DialContext,
		readFile:           os.ReadFile,
	}
}

func (reader *ReadOnlyServerCaddyRouteReader) ReadConfiguredServerCaddyRoute(
	ctx context.Context,
) (string, error) {
	if reader == nil {
		return "", ErrReadOnlyServerCaddyRouteNotConfigured
	}
	if reader.configurationError != nil {
		return "", fmt.Errorf("load read-only server SSH configuration: %w", reader.configurationError)
	}
	if err := reader.validateReadOnlyServerSSHConfiguration(); err != nil {
		return "", err
	}
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, reader.config.Timeout)
	defer cancel()

	knownHostsCallback, err := knownhosts.New(reader.config.KnownHostsPath)
	if err != nil {
		return "", fmt.Errorf("load server SSH known-hosts file: %w", err)
	}
	privateKey, err := reader.readFile(reader.config.PrivateKeyPath)
	if err != nil {
		return "", fmt.Errorf("read server SSH private key: %w", err)
	}
	signer, err := ssh.ParsePrivateKey(privateKey)
	if err != nil {
		return "", fmt.Errorf("parse server SSH private key: %w", err)
	}

	address := net.JoinHostPort(strings.TrimSpace(reader.config.Host), strconv.Itoa(reader.config.Port))
	connection, err := reader.dial(ctx, "tcp", address)
	if err != nil {
		return "", fmt.Errorf("connect to server for read-only Caddy inspection: %w", err)
	}
	sshClientConfig := &ssh.ClientConfig{
		User:            strings.TrimSpace(reader.config.User),
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(signer)},
		HostKeyCallback: knownHostsCallback,
		Timeout:         reader.config.Timeout,
	}
	clientConnection, channels, requests, err := ssh.NewClientConn(connection, address, sshClientConfig)
	if err != nil {
		_ = connection.Close()
		return "", fmt.Errorf("authenticate server read-only SSH connection: %w", err)
	}
	client := ssh.NewClient(clientConnection, channels, requests)
	defer func() { _ = client.Close() }()

	session, err := client.NewSession()
	if err != nil {
		return "", fmt.Errorf("open server read-only SSH session: %w", err)
	}
	defer func() { _ = session.Close() }()
	output := newReadOnlyServerCaddyBoundedOutput(reader.config.MaxOutputBytes)
	errorOutput := newReadOnlyServerCaddyBoundedOutput(readOnlyServerCaddyErrorOutputBytes)
	session.Stdout = output
	session.Stderr = errorOutput
	if err := session.Run(readOnlyServerCaddyRouteCommand(reader.config.Workdir)); err != nil {
		return "", fmt.Errorf("read configured server Caddy route: %w: %s", err, strings.TrimSpace(errorOutput.String()))
	}
	return strings.TrimSpace(output.String()), nil
}

func (reader *ReadOnlyServerCaddyRouteReader) validateReadOnlyServerSSHConfiguration() error {
	if reader == nil || strings.TrimSpace(reader.config.Host) == "" ||
		!isReadOnlyServerCaddySSHUser(reader.config.User) ||
		reader.config.PrivateKeyPath == "" || reader.config.KnownHostsPath == "" ||
		reader.config.Workdir == "" {
		return ErrReadOnlyServerCaddyRouteNotConfigured
	}
	if reader.config.Port < 1 || reader.config.Port > 65535 ||
		!isReadOnlyServerCaddySafePath(reader.config.PrivateKeyPath) ||
		!isReadOnlyServerCaddySafePath(reader.config.KnownHostsPath) ||
		!isReadOnlyServerCaddySafePath(reader.config.Workdir) {
		return fmt.Errorf("%w: SSH target configuration is invalid", ErrReadOnlyServerCaddyRouteInvalidConfig)
	}
	if reader.dial == nil || reader.readFile == nil {
		return ErrReadOnlyServerCaddyRouteNotConfigured
	}
	return nil
}

func readOnlyServerCaddyRouteCommand(workdir string) string {
	return "cd -- " + quoteReadOnlyServerShellArgument(workdir) + " && python3 -c " +
		quoteReadOnlyServerShellArgument(readOnlyServerCaddyRoutePythonScript)
}

func quoteReadOnlyServerShellArgument(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}

func loadReadOnlyServerCaddyRouteSSHConfigurationFromEnvironment() (
	readOnlyServerCaddyRouteSSHConfiguration,
	error,
) {
	port, err := readOnlyServerCaddyPositiveEnvironmentInteger(
		readOnlyServerCaddySSHPortEnv,
		legacyReadOnlyServerCaddySSHPortEnv,
		readOnlyServerCaddyDefaultSSHPort,
	)
	if err != nil {
		return readOnlyServerCaddyRouteSSHConfiguration{}, err
	}
	_, err = readOnlyServerCaddyPositiveEnvironmentInteger(
		readOnlyServerCaddySSHTimeoutEnv,
		legacyReadOnlyServerCaddySSHTimeoutEnv,
		int(readOnlyServerCaddyDefaultTimeout/time.Second),
	)
	if err != nil {
		return readOnlyServerCaddyRouteSSHConfiguration{}, err
	}
	return readOnlyServerCaddyRouteSSHConfiguration{
		Host:           readOnlyServerCaddyEnvironmentValue(readOnlyServerCaddySSHHostEnv, legacyReadOnlyServerCaddySSHHostEnv),
		Port:           port,
		User:           readOnlyServerCaddyEnvironmentValue(readOnlyServerCaddySSHUserEnv, legacyReadOnlyServerCaddySSHUserEnv),
		PrivateKeyPath: readOnlyServerCaddyEnvironmentValue(readOnlyServerCaddySSHPrivateKeyEnv, legacyReadOnlyServerCaddySSHPrivateKeyEnv),
		KnownHostsPath: readOnlyServerCaddyEnvironmentValue(readOnlyServerCaddySSHKnownHostsEnv, legacyReadOnlyServerCaddySSHKnownHostsEnv),
		Workdir:        readOnlyServerCaddyEnvironmentValue(readOnlyServerCaddySSHWorkdirEnv, legacyReadOnlyServerCaddySSHWorkdirEnv),
		Timeout:        readOnlyServerCaddyDefaultTimeout,
		MaxOutputBytes: readOnlyServerCaddyMaxOutputBytes,
	}, nil
}

func readOnlyServerCaddyEnvironmentValue(primaryName, legacyName string) string {
	if value := strings.TrimSpace(os.Getenv(primaryName)); value != "" {
		return value
	}
	return strings.TrimSpace(os.Getenv(legacyName))
}

func readOnlyServerCaddyPositiveEnvironmentInteger(primaryName, legacyName string, fallback int) (int, error) {
	name := primaryName
	raw := strings.TrimSpace(os.Getenv(primaryName))
	if raw == "" {
		name = legacyName
		raw = strings.TrimSpace(os.Getenv(legacyName))
	}
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer", name)
	}
	return value, nil
}

func isReadOnlyServerCaddySSHUser(value string) bool {
	value = strings.TrimSpace(value)
	if len(value) == 0 || len(value) > 32 {
		return false
	}
	for index := 0; index < len(value); index++ {
		character := value[index]
		if index == 0 {
			if (character < 'a' || character > 'z') && character != '_' {
				return false
			}
			continue
		}
		if (character < 'a' || character > 'z') &&
			(character < '0' || character > '9') &&
			character != '_' && character != '-' {
			return false
		}
	}
	return true
}

func isReadOnlyServerCaddySafePath(value string) bool {
	value = strings.TrimSpace(value)
	if !path.IsAbs(value) || strings.Contains(value, "..") {
		return false
	}
	for index := 0; index < len(value); index++ {
		character := value[index]
		if (character >= 'a' && character <= 'z') ||
			(character >= 'A' && character <= 'Z') ||
			(character >= '0' && character <= '9') ||
			character == '/' || character == '.' || character == '_' || character == '-' {
			continue
		}
		return false
	}
	return true
}

type readOnlyServerCaddyBoundedOutput struct {
	mu        sync.Mutex
	buffer    bytes.Buffer
	limit     int
	truncated bool
}

func newReadOnlyServerCaddyBoundedOutput(limit int) *readOnlyServerCaddyBoundedOutput {
	return &readOnlyServerCaddyBoundedOutput{limit: limit}
}

func (output *readOnlyServerCaddyBoundedOutput) Write(value []byte) (int, error) {
	if output == nil {
		return len(value), nil
	}
	output.mu.Lock()
	defer output.mu.Unlock()
	if output.limit <= 0 || output.buffer.Len() >= output.limit {
		output.truncated = output.truncated || len(value) > 0
		return len(value), nil
	}
	remaining := output.limit - output.buffer.Len()
	if len(value) > remaining {
		_, _ = output.buffer.Write(value[:remaining])
		output.truncated = true
		return len(value), nil
	}
	_, _ = output.buffer.Write(value)
	return len(value), nil
}

func (output *readOnlyServerCaddyBoundedOutput) String() string {
	if output == nil {
		return ""
	}
	output.mu.Lock()
	defer output.mu.Unlock()
	value := output.buffer.String()
	if output.truncated {
		return value + "\n[stream output truncated]"
	}
	return value
}
