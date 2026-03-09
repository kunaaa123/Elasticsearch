package config

import "os"

type Config struct {
	MySQLHost string
	MySQLPort string
	MySQLUser string
	MySQLPass string
	MySQLDB   string

	MQURL          string
	MQExchange     string
	MQExchangeType string
	MQRoutingKey   string
	MQQueue        string

	// ES
	ESURL           string
	ESBranchIndex   string
	ESProductIndex  string
	ESInterestIndex string
}

func LoadConfig() Config {
	return Config{
		MySQLHost: env("MYSQL_HOST", "localhost"),
		MySQLPort: env("MYSQL_PORT", "3306"),
		MySQLUser: env("MYSQL_USER", "root"),
		MySQLPass: env("MYSQL_PASS", "root"),
		MySQLDB:   env("MYSQL_DB", "TESTES"),

		MQURL:          env("MQ_URL", "amqp://guest:guest@localhost:5673/"),
		MQExchange:     env("MQ_EXCHANGE", "domain.events"),
		MQExchangeType: env("MQ_EX_TYPE", "topic"),
		MQRoutingKey:   env("MQ_ROUTING_KEY", "domain.events"),
		MQQueue:        env("MQ_QUEUE", "domain.events.queue"),

		ESURL:           env("ES_URL", "http://localhost:9200"),
		ESBranchIndex:   env("ES_BRANCH_INDEX", "branches"),
		ESProductIndex:  env("ES_PRODUCT_INDEX", "products"),
		ESInterestIndex: env("ES_INTEREST_INDEX", "interests"),
	}
}

func env(key, def string) string {
	val := os.Getenv(key)
	if val == "" {
		return def
	}
	return val
}
