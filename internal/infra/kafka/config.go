package kafka

import (
	"crypto/tls"
	"net"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/pkg/sasl"
	"github.com/twmb/franz-go/pkg/sasl/plain"
	"github.com/twmb/franz-go/pkg/sasl/scram"
)

type Config struct {
	Brokers  []string `env:"KAFKA_PRODUCER_BROKERS,required,notEmpty"`
	ClientID string   `env:"KAFKA_PRODUCER_CLIENT_ID,required,notEmpty"`
	Topic    string   `env:"KAFKA_PRODUCER_TOPIC,required,notEmpty"`

	SASLMechanism string `env:"KAFKA_PRODUCER_SASL_MECHANISM"`
	Username      string `env:"KAFKA_PRODUCER_USERNAME"`
	Password      string `env:"KAFKA_PRODUCER_PASSWORD"`
	TLS           bool   `env:"KAFKA_PRODUCER_TLS"`

	DialTimeout      time.Duration `env:"KAFKA_PRODUCER_DIAL_TIMEOUT,required,notEmpty"`
	RequestTimeout   time.Duration `env:"KAFKA_PRODUCER_REQUEST_TIMEOUT,required,notEmpty"`
	DeliveryTimeout  time.Duration `env:"KAFKA_PRODUCER_DELIVERY_TIMEOUT,required,notEmpty"`
	MaxBufferedBytes int           `env:"KAFKA_PRODUCER_MAX_BUFFERED_BYTES,required,notEmpty"`
	MaxBufferedRecs  int           `env:"KAFKA_PRODUCER_MAX_BUFFERED_RECORDS,required,notEmpty"`

	GracefulShutdownTimeout time.Duration `env:"KAFKA_PRODUCER_GRACEFUL_SHUTDOWN_TIMEOUT,required,notEmpty"`
}

func (c Config) ClientOptions() []kgo.Opt {
	opts := []kgo.Opt{
		kgo.SeedBrokers(c.Brokers...),
		kgo.ClientID(c.ClientID),
		kgo.DefaultProduceTopic(c.Topic),
		kgo.DialTimeout(c.DialTimeout),
		kgo.RequestTimeoutOverhead(c.RequestTimeout),
		kgo.RecordDeliveryTimeout(c.DeliveryTimeout),
		kgo.MaxBufferedBytes(c.MaxBufferedBytes),
		kgo.MaxBufferedRecords(c.MaxBufferedRecs),
	}

	if mechanism := SASLMechanism(c.SASLMechanism, c.Username, c.Password); mechanism != nil {
		opts = append(opts, kgo.SASL(mechanism))
	}

	if tlsCfg := TLSConfig(c.TLS, c.Brokers[0]); tlsCfg != nil {
		opts = append(opts, kgo.DialTLSConfig(tlsCfg))
	}

	return opts
}

// SASLMechanism собирает механизм аутентификации по имени: plain | scram-sha-256 | scram-sha-512,
// пустое или неизвестное имя отключает аутентификацию
func SASLMechanism(name, user, pass string) sasl.Mechanism {
	switch name {
	case "plain":
		return plain.Auth{User: user, Pass: pass}.AsMechanism()
	case "scram-sha-256":
		return scram.Auth{User: user, Pass: pass}.AsSha256Mechanism()
	case "scram-sha-512":
		return scram.Auth{User: user, Pass: pass}.AsSha512Mechanism()
	default:
		return nil
	}
}

// TLSConfig собирает конфиг TLS для подключения к брокеру; ServerName берётся из адреса,
// иначе проверка сертификата пойдёт по IP-хосту и сломается
func TLSConfig(enabled bool, broker string) *tls.Config {
	if !enabled {
		return nil
	}

	return &tls.Config{
		MinVersion: tls.VersionTLS12,
		ServerName: host(broker),
	}
}

func host(broker string) string {
	host, _, err := net.SplitHostPort(broker)
	if err != nil {
		return broker
	}

	return host
}
