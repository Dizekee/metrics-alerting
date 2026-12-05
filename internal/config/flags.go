package config

import (
	"flag"
	"os"
)



func ParseFlags() ServerConfig {
	var cfg ServerConfig

	flag.StringVar(&cfg.RunAddr, "a", "localhost:8080", "address and port to run server")
	flag.StringVar(&cfg.LogLevel, "l", "info", "log level")
	
	flag.Parse()
	if envRunAddr := os.Getenv("ADDRESS"); envRunAddr != "" {
		cfg.RunAddr = envRunAddr
	}

	if envLogLevel := os.Getenv("LOG_LEVEL"); envLogLevel != "" {
        cfg.LogLevel = envLogLevel
    }

	return cfg
}
