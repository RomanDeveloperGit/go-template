package httpserver

import (
	"net"
	"strconv"
	"time"
)

type Config struct {
	Host     string `env:"HTTP_SERVER_HOST,required,notEmpty"`
	Port     uint16 `env:"HTTP_SERVER_PORT,required,notEmpty"`
	Protocol string `env:"HTTP_SERVER_PROTOCOL,required,notEmpty"`

	ReadHeaderTimeout time.Duration `env:"HTTP_SERVER_READ_HEADER_TIMEOUT,required,notEmpty"`
	ReadTimeout       time.Duration `env:"HTTP_SERVER_READ_TIMEOUT,required,notEmpty"`
	WriteTimeout      time.Duration `env:"HTTP_SERVER_WRITE_TIMEOUT,required,notEmpty"`
	IdleTimeout       time.Duration `env:"HTTP_SERVER_IDLE_TIMEOUT,required,notEmpty"`

	GracefulShutdownTimeout time.Duration `env:"HTTP_SERVER_GRACEFUL_SHUTDOWN_TIMEOUT,required,notEmpty"`
}

func (c Config) Addr() string {
	return net.JoinHostPort(c.Host, strconv.FormatUint(uint64(c.Port), 10))
}
