package main

import (
	"flag"
	"os"
)

type Config struct {
	Addr    string
	Console string
}

func LoadConfig(args []string) (Config, error) {
	flags := flag.NewFlagSet("baggage", flag.ContinueOnError)
	addr := flags.String("addr", ":8080", "listen address")
	console := flags.String("console", "web/console.html", "console page path")
	if err := flags.Parse(args); err != nil {
		return Config{}, err
	}
	if value := os.Getenv("BAGGAGE_ADDR"); value != "" {
		*addr = value
	}
	if value := os.Getenv("BAGGAGE_CONSOLE"); value != "" {
		*console = value
	}
	return Config{Addr: *addr, Console: *console}, nil
}
