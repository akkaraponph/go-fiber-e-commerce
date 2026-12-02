package configs

import (
	"strconv"

	"github.com/spf13/viper"
)

var (
	APP_API_VERSION string
	APP_NAME        string
	APP_ENV         string
	APP_DEBUG_MODE  bool

	VERSION string

	DB_URL           string
	DB_RUN_MIGRATION bool
	DB_RUN_SEEDER    bool

	// DEV_AUTH trusts the X-User-ID header as identity. Development only.
	DEV_AUTH bool

	SERVER_HTTP_PORT string

	// KAFKA_BROKER_URL is a comma-separated Kafka-protocol broker list
	// (Redpanda localhost:19092, Apache Kafka localhost:29092).
	KAFKA_BROKER_URL string
)

func init() {
	NewViperConfig()

	var err error
	APP_DEBUG_MODE, err = strconv.ParseBool(viper.GetString("APP_DEBUG_MODE"))
	if err != nil {
		APP_DEBUG_MODE = false
	}
	VERSION = "1.0.1"

	APP_API_VERSION = "v1"
	SERVER_HTTP_PORT = viper.GetString("APP_PORT")

	APP_NAME = viper.GetString("APP_NAME")
	APP_ENV = viper.GetString("APP_ENV")

	DB_URL = viper.GetString("DB_URL")
	KAFKA_BROKER_URL = viper.GetString("KAFKA_BROKER_URL")

	DB_RUN_MIGRATION, err = strconv.ParseBool(viper.GetString("DB_RUN_MIGRATION"))
	if err != nil {
		DB_RUN_MIGRATION = false
	}

	DEV_AUTH, _ = strconv.ParseBool(viper.GetString("DEV_AUTH"))

	DB_RUN_SEEDER, err = strconv.ParseBool(viper.GetString("DB_RUN_SEEDER"))
	if err != nil {
		DB_RUN_SEEDER = false
	}

}
