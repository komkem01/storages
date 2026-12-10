package config

import (
	"storage/app/modules/example"
	exampletwo "storage/app/modules/example-two"
	"storage/app/modules/sentry"
	"storage/app/modules/specs"
	"storage/app/modules/storage"
	"storage/internal/kafka"
	"storage/internal/log"
	"storage/internal/otel/collector"
)

// Config is a struct that contains all the configuration of the application.
type Config struct {
	Database Database

	AppName     string
	AppKey      string
	Environment string
	Specs       specs.Config
	Debug       bool

	Port           int
	HttpJsonNaming string

	SslCaPath      string
	SslPrivatePath string
	SslCertPath    string

	Otel   collector.Config
	Sentry sentry.Config

	Kafka kafka.Config
	Log   log.Option

	Example example.Config

	ExampleTwo exampletwo.Config
	S3         storage.Config
}

var App = Config{
	Specs: specs.Config{
		Version: "v1",
	},
	Database: database,
	Kafka:    kafkaConf,

	AppName: "go_app",
	Port:    8080,
	AppKey:  "secret",
	Debug:   false,

	HttpJsonNaming: "snake_case",

	SslCaPath:      "storage/cert/ca.pem",
	SslPrivatePath: "storage/cert/server.pem",
	SslCertPath:    "storage/cert/server-key.pem",

	Otel: collector.Config{
		CollectorEndpoint: "",
		LogMode:           "noop",
		TraceMode:         "noop",
		MetricMode:        "noop",
		TraceRatio:        0.01,
	},
	S3: storage.Config{
		Endpoint:             "localhost:9000",
		AccessKeyId:          "minioadmin",
		SecretAccessKey:      "minioadmin",
		BucketName:           "storages",
		UseSSL:               false,
		PresignExpireSeconds: 900,
		MaxUploadBytes:       50 << 20, // 50 MB
	},
}
