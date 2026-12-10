package kafka

import (
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	clientkafka "go-template/internal/client/kafka"
)

type Config struct {
	Brokers  []string `env:"KAFKA_CONSUMER_BROKERS,required,notEmpty"`
	ClientID string   `env:"KAFKA_CONSUMER_CLIENT_ID,required,notEmpty"`
	Group    string   `env:"KAFKA_CONSUMER_GROUP,required,notEmpty"`
	Topics   []string `env:"KAFKA_CONSUMER_TOPICS,required,notEmpty"`

	SASLMechanism string `env:"KAFKA_CONSUMER_SASL_MECHANISM"`
	Username      string `env:"KAFKA_CONSUMER_USERNAME"`
	Password      string `env:"KAFKA_CONSUMER_PASSWORD"`
	TLS           bool   `env:"KAFKA_CONSUMER_TLS"`

	DialTimeout      time.Duration `env:"KAFKA_CONSUMER_DIAL_TIMEOUT,required,notEmpty"`
	SessionTimeout   time.Duration `env:"KAFKA_CONSUMER_SESSION_TIMEOUT,required,notEmpty"`
	RebalanceTimeout time.Duration `env:"KAFKA_CONSUMER_REBALANCE_TIMEOUT,required,notEmpty"`
	HeartbeatTimeout time.Duration `env:"KAFKA_CONSUMER_HEARTBEAT_TIMEOUT,required,notEmpty"`
	FetchMaxWait     time.Duration `env:"KAFKA_CONSUMER_FETCH_MAX_WAIT,required,notEmpty"`

	MaxPollRecords int `env:"KAFKA_CONSUMER_MAX_POLL_RECORDS,required,notEmpty"`

	GracefulShutdownTimeout time.Duration `env:"KAFKA_CONSUMER_GRACEFUL_SHUTDOWN_TIMEOUT,required,notEmpty"`
}

func (c Config) ClientOptions() []kgo.Opt {
	opts := []kgo.Opt{
		kgo.SeedBrokers(c.Brokers...),
		kgo.ClientID(c.ClientID),
		kgo.ConsumerGroup(c.Group),
		kgo.ConsumeTopics(c.Topics...),
		// Коммитим вручную после обработки записи: авто-коммит успевает
		// сдвинуть offset до того, как запись действительно обработана
		kgo.DisableAutoCommit(),
		kgo.DialTimeout(c.DialTimeout),
		kgo.SessionTimeout(c.SessionTimeout),
		kgo.RebalanceTimeout(c.RebalanceTimeout),
		kgo.HeartbeatInterval(c.HeartbeatTimeout),
		kgo.FetchMaxWait(c.FetchMaxWait),
	}

	if mechanism := clientkafka.SASLMechanism(
		c.SASLMechanism,
		c.Username,
		c.Password,
	); mechanism != nil {
		opts = append(opts, kgo.SASL(mechanism))
	}

	if tlsCfg := clientkafka.TLSConfig(c.TLS, c.Brokers[0]); tlsCfg != nil {
		opts = append(opts, kgo.DialTLSConfig(tlsCfg))
	}

	return opts
}
