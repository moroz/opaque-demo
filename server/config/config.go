package config

import (
	"log"
	"net"
	"os"
)

func MustGetenv(name string) string {
	val := os.Getenv(name)
	if val == "" {
		log.Fatalf("FATAL: Environment variable %s is not set!", name)
	}
	return name
}

func GetenvWithDefault(name, def string) string {
	val := os.Getenv(name)
	if val == "" {
		return def
	}
	return val
}

var Port = GetenvWithDefault("PORT", "3000")
var Host = GetenvWithDefault("HOST", "127.0.0.1")
var ListenOn = net.JoinHostPort(Host, Port)
