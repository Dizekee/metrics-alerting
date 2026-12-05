package main

import (
	"flag"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Dizekee/metrics-alerting.git/internal/agent"
)

func parseFlags() agent.AgentConfig {
	var (
		urlAddr   string
		pollSec   int
		reportSec int
	)

	flag.StringVar(&urlAddr, "a", "localhost:8080", "server URL")
	flag.IntVar(&pollSec, "p", 2, "pool interval")
	flag.IntVar(&reportSec, "r", 10, "report interval")

	flag.Parse()

	if envUrlAddr := os.Getenv("ADDRESS"); envUrlAddr != "" {
		urlAddr = envUrlAddr
	}
	if envPoolSec := os.Getenv("REPORT_INTERVAL"); envPoolSec != "" {
		if envPoolSecInt, err := strconv.Atoi(envPoolSec); err == nil {
			pollSec = envPoolSecInt
		}
	}
	if envreportSec := os.Getenv("POLL_INTERVAL"); envreportSec != "" {
		if envReportSecInt, err := strconv.Atoi(envreportSec); err == nil {
			pollSec = envReportSecInt
		}
	}

	if !strings.HasPrefix(urlAddr, "http://") &&
		!strings.HasPrefix(urlAddr, "https://") {
		urlAddr = "http://" + urlAddr
	}

	return agent.AgentConfig{
		Sender: agent.SenderConfig{
			URLAddr:        urlAddr,
			ReportInterval: time.Duration(reportSec) * time.Second,
		},
		Poller: agent.PollerConfig{
			PollInterval: time.Duration(pollSec) * time.Second,
		},
	}
}
