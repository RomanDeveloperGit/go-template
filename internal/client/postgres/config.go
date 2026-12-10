package postgres

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	Host     string `env:"POSTGRES_HOST,required,notEmpty"`
	Port     uint16 `env:"POSTGRES_PORT,required,notEmpty"`
	User     string `env:"POSTGRES_USER,required,notEmpty"`
	Password string `env:"POSTGRES_PASSWORD,required,notEmpty"`
	Database string `env:"POSTGRES_DATABASE,required,notEmpty"`
	SSLMode  string `env:"POSTGRES_SSL_MODE,required,notEmpty"`

	MaxConns          int32         `env:"POSTGRES_MAX_CONNS,required,notEmpty"`
	MinConns          int32         `env:"POSTGRES_MIN_CONNS"`
	MaxConnLifetime   time.Duration `env:"POSTGRES_MAX_CONN_LIFETIME,required,notEmpty"`
	MaxConnIdleTime   time.Duration `env:"POSTGRES_MAX_CONN_IDLE_TIME,required,notEmpty"`
	HealthCheckPeriod time.Duration `env:"POSTGRES_HEALTH_CHECK_PERIOD,required,notEmpty"`
	ConnectTimeout    time.Duration `env:"POSTGRES_CONNECT_TIMEOUT,required,notEmpty"`

	GracefulShutdownTimeout time.Duration `env:"POSTGRES_GRACEFUL_SHUTDOWN_TIMEOUT,required,notEmpty"`
}

func (c Config) DSN() string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.User, c.Password),
		Host:     net.JoinHostPort(c.Host, strconv.FormatUint(uint64(c.Port), 10)),
		Path:     "/" + c.Database,
		RawQuery: url.Values{"sslmode": {c.SSLMode}}.Encode(),
	}

	return u.String()
}

func (c Config) PoolConfig() (*pgxpool.Config, error) {
	poolCfg, err := pgxpool.ParseConfig(c.DSN())
	if err != nil {
		return nil, fmt.Errorf("parse postgres config: %w", err)
	}

	poolCfg.MaxConns = c.MaxConns
	poolCfg.MinConns = c.MinConns
	poolCfg.MaxConnLifetime = c.MaxConnLifetime
	poolCfg.MaxConnIdleTime = c.MaxConnIdleTime
	poolCfg.HealthCheckPeriod = c.HealthCheckPeriod
	// connect_timeout в DSN pgx принимает только целые секунды, поэтому таймаут
	// передаём полем ConnConfig: он сохраняет субсекундную точность
	poolCfg.ConnConfig.ConnectTimeout = c.ConnectTimeout

	return poolCfg, nil
}
