package clickhouse

import (
	"net"
	"strconv"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
)

type Config struct {
	Host     string `env:"CLICKHOUSE_HOST,required,notEmpty"`
	Port     uint16 `env:"CLICKHOUSE_PORT,required,notEmpty"`
	User     string `env:"CLICKHOUSE_USER,required,notEmpty"`
	Password string `env:"CLICKHOUSE_PASSWORD"`
	Database string `env:"CLICKHOUSE_DATABASE,required,notEmpty"`

	MaxOpenConns    int           `env:"CLICKHOUSE_MAX_OPEN_CONNS,required,notEmpty"`
	MaxIdleConns    int           `env:"CLICKHOUSE_MAX_IDLE_CONNS"`
	ConnMaxLifetime time.Duration `env:"CLICKHOUSE_CONN_MAX_LIFETIME,required,notEmpty"`
	DialTimeout     time.Duration `env:"CLICKHOUSE_DIAL_TIMEOUT,required,notEmpty"`
	ReadTimeout     time.Duration `env:"CLICKHOUSE_READ_TIMEOUT,required,notEmpty"`

	GracefulShutdownTimeout time.Duration `env:"CLICKHOUSE_GRACEFUL_SHUTDOWN_TIMEOUT,required,notEmpty"`
}

func (c Config) Addr() string {
	return net.JoinHostPort(c.Host, strconv.FormatUint(uint64(c.Port), 10))
}

func (c Config) Options() *clickhouse.Options {
	return &clickhouse.Options{
		Addr: []string{c.Addr()},
		Auth: clickhouse.Auth{
			Database: c.Database,
			Username: c.User,
			Password: c.Password,
		},
		MaxOpenConns:    c.MaxOpenConns,
		MaxIdleConns:    c.MaxIdleConns,
		ConnMaxLifetime: c.ConnMaxLifetime,
		DialTimeout:     c.DialTimeout,
		ReadTimeout:     c.ReadTimeout,
	}
}
