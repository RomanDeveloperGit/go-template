package redis

import (
	"crypto/tls"
	"net"
	"strconv"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

type Config struct {
	Host     string `env:"REDIS_HOST,required,notEmpty"`
	Port     uint16 `env:"REDIS_PORT,required,notEmpty"`
	Username string `env:"REDIS_USERNAME"`
	Password string `env:"REDIS_PASSWORD"`
	Database int    `env:"REDIS_DATABASE,required,notEmpty"`
	TLS      bool   `env:"REDIS_TLS"`

	MaxConns        int           `env:"REDIS_MAX_CONNS,required,notEmpty"`
	MinConns        int           `env:"REDIS_MIN_CONNS"`
	MaxConnLifetime time.Duration `env:"REDIS_MAX_CONN_LIFETIME,required,notEmpty"`
	MaxConnIdleTime time.Duration `env:"REDIS_MAX_CONN_IDLE_TIME,required,notEmpty"`
	PoolTimeout     time.Duration `env:"REDIS_POOL_TIMEOUT,required,notEmpty"`
	ConnectTimeout  time.Duration `env:"REDIS_CONNECT_TIMEOUT,required,notEmpty"`

	GracefulShutdownTimeout time.Duration `env:"REDIS_GRACEFUL_SHUTDOWN_TIMEOUT,required,notEmpty"`
}

func (c Config) Addr() string {
	return net.JoinHostPort(c.Host, strconv.FormatUint(uint64(c.Port), 10))
}

func (c Config) ClientOptions() *goredis.Options {
	opts := &goredis.Options{
		Addr:                  c.Addr(),
		Username:              c.Username,
		Password:              c.Password,
		DB:                    c.Database,
		PoolSize:              c.MaxConns,
		MinIdleConns:          c.MinConns,
		ConnMaxLifetime:       c.MaxConnLifetime,
		ConnMaxIdleTime:       c.MaxConnIdleTime,
		PoolTimeout:           c.PoolTimeout,
		DialTimeout:           c.ConnectTimeout,
		ContextTimeoutEnabled: true,
	}

	if c.TLS {
		// ServerName берём из конфигурации, иначе проверка сертификата
		// пойдёт по адресу из DSN и сломается на IP-хосте
		opts.TLSConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
			ServerName: c.Host,
		}
	}

	return opts
}
