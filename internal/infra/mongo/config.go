package mongo

import (
	"net"
	"net/url"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Config struct {
	Host       string `env:"MONGO_HOST,required,notEmpty"`
	Port       uint16 `env:"MONGO_PORT,required,notEmpty"`
	User       string `env:"MONGO_USER"`
	Password   string `env:"MONGO_PASSWORD"`
	Database   string `env:"MONGO_DATABASE,required,notEmpty"`
	AuthSource string `env:"MONGO_AUTH_SOURCE,required,notEmpty"`

	MaxPoolSize            uint64        `env:"MONGO_MAX_POOL_SIZE,required,notEmpty"`
	MinPoolSize            uint64        `env:"MONGO_MIN_POOL_SIZE"`
	MaxConnIdleTime        time.Duration `env:"MONGO_MAX_CONN_IDLE_TIME,required,notEmpty"`
	ConnectTimeout         time.Duration `env:"MONGO_CONNECT_TIMEOUT,required,notEmpty"`
	ServerSelectionTimeout time.Duration `env:"MONGO_SERVER_SELECTION_TIMEOUT,required,notEmpty"`

	GracefulShutdownTimeout time.Duration `env:"MONGO_GRACEFUL_SHUTDOWN_TIMEOUT,required,notEmpty"`
}

func (c Config) URI() string {
	u := url.URL{
		Scheme: "mongodb",
		Host:   net.JoinHostPort(c.Host, strconv.FormatUint(uint64(c.Port), 10)),
		Path:   "/" + c.Database,
	}

	// Пустой пользователь в url.UserPassword даёт "://:password@", поэтому
	// учётные данные добавляем только при заданном логине
	if c.User != "" {
		u.User = url.UserPassword(c.User, c.Password)
	}

	u.RawQuery = url.Values{"authSource": {c.AuthSource}}.Encode()

	return u.String()
}

func (c Config) ClientOptions() *options.ClientOptions {
	return options.Client().
		ApplyURI(c.URI()).
		SetMaxPoolSize(c.MaxPoolSize).
		SetMinPoolSize(c.MinPoolSize).
		SetMaxConnIdleTime(c.MaxConnIdleTime).
		SetConnectTimeout(c.ConnectTimeout).
		SetServerSelectionTimeout(c.ServerSelectionTimeout)
}
