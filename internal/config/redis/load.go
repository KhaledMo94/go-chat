package redis

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
)

// Config is the connection and pool configuration for Redis.
type Config struct {
	Host             string
	Port             int
	Password         string
	DB               int
	PoolSize         int
	MinIdleConns     int
	HeartbeatSeconds int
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

// WithPassword sets the server password.
func WithPassword(password string) Option {
	return func(c *Config) { c.Password = password }
}

// WithDB sets the logical database number.
func WithDB(db int) Option {
	return func(c *Config) { c.DB = db }
}

// WithPoolSize sets the maximum pool size.
func WithPoolSize(n int) Option {
	return func(c *Config) { c.PoolSize = n }
}

// WithMinIdleConns sets the minimum idle connections.
func WithMinIdleConns(n int) Option {
	return func(c *Config) { c.MinIdleConns = n }
}

// WithHeartbeatSeconds sets how long a stored heartbeat key stays alive.
func WithHeartbeatSeconds(seconds int) Option {
	return func(c *Config) { c.HeartbeatSeconds = seconds }
}

func defaultConfig() Config {
	return Config{
		Host:             "localhost",
		Port:             6379,
		Password:         "gochat",
		DB:               0,
		PoolSize:         10,
		MinIdleConns:     2,
		HeartbeatSeconds: 120,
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

// Load reads Redis settings from the environment.
func Load(opts ...Option) (Config, error) {
	envOpts, err := optionsFromEnv()
	if err != nil {
		return Config{}, err
	}
	return NewConfig(append(envOpts, opts...)...)
}

func optionsFromEnv() ([]Option, error) {
	base := defaultConfig()

	port, err := envInt("REDIS_PORT", base.Port)
	if err != nil {
		return nil, err
	}
	db, err := envInt("REDIS_DB", base.DB)
	if err != nil {
		return nil, err
	}
	poolSize, err := envInt("REDIS_POOL_SIZE", base.PoolSize)
	if err != nil {
		return nil, err
	}
	minIdle, err := envInt("REDIS_MIN_IDLE_CONNS", base.MinIdleConns)
	if err != nil {
		return nil, err
	}
	heartbeat, err := envInt("HEARTBEAT_SECONDS", base.HeartbeatSeconds)
	if err != nil {
		return nil, err
	}

	return []Option{
		WithHost(envString("REDIS_HOST", base.Host)),
		WithPort(port),
		WithPassword(envString("REDIS_PASSWORD", base.Password)),
		WithDB(db),
		WithPoolSize(poolSize),
		WithMinIdleConns(minIdle),
		WithHeartbeatSeconds(heartbeat),
	}, nil
}

func (c Config) validate() error {
	if c.Host == "" {
		return fmt.Errorf("REDIS_HOST is required")
	}
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("REDIS_PORT must be between 1 and 65535")
	}
	if c.DB < 0 {
		return fmt.Errorf("REDIS_DB must be at least 0")
	}
	if c.PoolSize < 1 {
		return fmt.Errorf("REDIS_POOL_SIZE must be at least 1")
	}
	if c.MinIdleConns < 0 || c.MinIdleConns > c.PoolSize {
		return fmt.Errorf("REDIS_MIN_IDLE_CONNS must be between 0 and REDIS_POOL_SIZE")
	}
	if c.HeartbeatSeconds < 1 {
		return fmt.Errorf("HEARTBEAT_SECONDS must be at least 1")
	}
	return nil
}

// Addr returns host:port for the Redis client.
func (c Config) Addr() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

// URL returns a redis URL, including the password when one is set.
func (c Config) URL() string {
	u := url.URL{
		Scheme: "redis",
		Host:   c.Addr(),
		Path:   "/" + strconv.Itoa(c.DB),
	}
	if c.Password != "" {
		u.User = url.UserPassword("", c.Password)
	}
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
