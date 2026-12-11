package producer

import (
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	"go-template/internal/infra/kafka"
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

	if mechanism := kafka.SASLMechanism(c.SASLMechanism, c.Username, c.Password); mechanism != nil {
		opts = append(opts, kgo.SASL(mechanism))
	}

	if tlsCfg := kafka.TLSConfig(c.TLS, c.Brokers[0]); tlsCfg != nil {
		opts = append(opts, kgo.DialTLSConfig(tlsCfg))
	}

	return opts
}
