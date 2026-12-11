package kafka

import (
	"crypto/tls"
	"net"

	"github.com/twmb/franz-go/pkg/sasl"
	"github.com/twmb/franz-go/pkg/sasl/plain"
	"github.com/twmb/franz-go/pkg/sasl/scram"
)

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
