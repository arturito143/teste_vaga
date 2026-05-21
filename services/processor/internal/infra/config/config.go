package config

import (
	"os"
	"strconv"
)

type Config struct {
	AWSEndpoint          string
	AWSRegion            string
	RawEventsQueue       string
	ProcessedEventsQueue string
	WorkerCount          int
	ProcessorID          string
}

func Load() *Config {
	workerCount := 5
	if v := os.Getenv("WORKER_COUNT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			workerCount = n
		}
	}

	return &Config{
		AWSEndpoint:          getEnv("AWS_ENDPOINT", "http://localhost:4566"),
		AWSRegion:            getEnv("AWS_REGION", "us-east-1"),
		RawEventsQueue:       getEnv("RAW_EVENTS_QUEUE", "raw-events"),
		ProcessedEventsQueue: getEnv("PROCESSED_EVENTS_QUEUE", "processed-events"),
		WorkerCount:          workerCount,
		ProcessorID:          getEnv("PROCESSOR_ID", "processor-instance-1"),
	}
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}
