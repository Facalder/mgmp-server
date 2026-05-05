package main

import (
	"flag"

	"mgmp-server/internal/infrastructure"
)

func main() {
	healthcheck := flag.Bool("healthcheck", false, "Run healthcheck against the running server and exit")
	flag.Parse()

	if *healthcheck {
		runHealthcheck()
		return
	}

	infrastructure.RunServer()
}
