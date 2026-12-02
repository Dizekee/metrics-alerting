package config

import (
	"flag"
	"os"
)

var flagRunAddr = flag.String("a", "localhost:8080", "address and port to run server")

func ParseFlags() string {
	flag.Parse()
	if envRunAddr := os.Getenv("ADDRESS"); envRunAddr != "" {
		flagRunAddr = &envRunAddr
	}

	return *flagRunAddr
}
