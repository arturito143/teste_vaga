package config

import "os"

type Config struct {
	AWSEndpoint          string
	AWSRegion            string
	ProcessedEventsQueue string
	EventsTable          string
	DeveloperSummaryTable string
	APIPort              string
}

func Load() *Config {
	return &Config{
		AWSEndpoint:          getEnv("AWS_ENDPOINT", "http://localhost:4566"),
		AWSRegion:            getEnv("AWS_REGION", "us-east-1"),
		ProcessedEventsQueue: getEnv("PROCESSED_EVENTS_QUEUE", "processed-events"),
		EventsTable:          getEnv("EVENTS_TABLE", "events"),
		DeveloperSummaryTable: getEnv("DEVELOPER_SUMMARY_TABLE", "developer_summary"),
		APIPort:              getEnv("API_PORT", "8080"),
	}
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}
