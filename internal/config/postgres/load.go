package postgres

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
)

// Config is the connection and pool configuration for PostgreSQL.
type Config struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
	SSLMode  string
	MaxConns int
	MinConns int
}

// Option sets one Config field. Later options override earlier ones.
type Option func(*Config)

// WithHost sets the server host.
func WithHost(host string) Option {
	return func(c *Config) { c.Host = host }
}

// WithPort sets the server port.
func WithPort(port int) Option {
	return func(c *Config) { c.Port = port }
}

// WithUser sets the database user.
func WithUser(user string) Option {
	return func(c *Config) { c.User = user }
}

// WithPassword sets the database password.
func WithPassword(password string) Option {
	return func(c *Config) { c.Password = password }
}

// WithDatabase sets the database name.
func WithDatabase(database string) Option {
	return func(c *Config) { c.Database = database }
}

// WithSSLMode sets the sslmode query parameter.
func WithSSLMode(mode string) Option {
	return func(c *Config) { c.SSLMode = mode }
}

// WithMaxConns sets the maximum pool size.
func WithMaxConns(n int) Option {
	return func(c *Config) { c.MaxConns = n }
}

// WithMinConns sets the minimum pool size.
func WithMinConns(n int) Option {
	return func(c *Config) { c.MinConns = n }
}

func defaultConfig() Config {
	return Config{
		Host:     "localhost",
		Port:     5432,
		User:     "gochat",
		Password: "gochat",
		Database: "gochat",
		SSLMode:  "disable",
		MaxConns: 10,
		MinConns: 2,
	}
}

// NewConfig returns Config with defaults, then applies opts.
func NewConfig(opts ...Option) (Config, error) {
	cfg := defaultConfig()
	for _, opt := range opts {
		opt(&cfg)
	}
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Load reads Postgres settings from the environment.
func Load(opts ...Option) (Config, error) {
	envOpts, err := optionsFromEnv()
	if err != nil {
		return Config{}, err
	}
	return NewConfig(append(envOpts, opts...)...)
}

func optionsFromEnv() ([]Option, error) {
	base := defaultConfig()

	port, err := envInt("POSTGRES_PORT", base.Port)
	if err != nil {
		return nil, err
	}
	maxConns, err := envInt("POSTGRES_MAX_CONNS", base.MaxConns)
	if err != nil {
		return nil, err
	}
	minConns, err := envInt("POSTGRES_MIN_CONNS", base.MinConns)
	if err != nil {
		return nil, err
	}

	return []Option{
		WithHost(envString("POSTGRES_HOST", base.Host)),
		WithPort(port),
		WithUser(envString("POSTGRES_USER", base.User)),
		WithPassword(envString("POSTGRES_PASSWORD", base.Password)),
		WithDatabase(envString("POSTGRES_DB", base.Database)),
		WithSSLMode(envString("POSTGRES_SSLMODE", base.SSLMode)),
		WithMaxConns(maxConns),
		WithMinConns(minConns),
	}, nil
}

func (c Config) validate() error {
	if c.Host == "" {
		return fmt.Errorf("POSTGRES_HOST is required")
	}
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("POSTGRES_PORT must be between 1 and 65535")
	}
	if c.User == "" {
		return fmt.Errorf("POSTGRES_USER is required")
	}
	if c.Database == "" {
		return fmt.Errorf("POSTGRES_DB is required")
	}
	if c.SSLMode == "" {
		return fmt.Errorf("POSTGRES_SSLMODE is required")
	}
	if c.MaxConns < 1 {
		return fmt.Errorf("POSTGRES_MAX_CONNS must be at least 1")
	}
	if c.MinConns < 0 || c.MinConns > c.MaxConns {
		return fmt.Errorf("POSTGRES_MIN_CONNS must be between 0 and POSTGRES_MAX_CONNS")
	}
	return nil
}

// DSN returns a postgres URL suitable for database/sql and pgx.
func (c Config) DSN() string {
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.User, c.Password),
		Host:   net.JoinHostPort(c.Host, strconv.Itoa(c.Port)),
		Path:   "/" + c.Database,
	}
	q := u.Query()
	q.Set("sslmode", c.SSLMode)
	u.RawQuery = q.Encode()
	return u.String()
}

func envString(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) (int, error) {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", key, err)
	}
	return n, nil
}
