package config

import (
	"encoding/base64"
	"log"
	"net"
	"os"
)

func MustGetenv(name string) string {
	val := os.Getenv(name)
	if val == "" {
		log.Fatalf("FATAL: Environment variable %s is not set!", name)
	}
	return val
}

func MustGetenvBase64(name string) []byte {
	val := MustGetenv(name)
	bytes, err := base64.StdEncoding.DecodeString(val)
	if err != nil {
		log.Fatalf("FATAL: Could not decode environment variable %s from Base64: %v", name, err)
	}
	return bytes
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

var OpaqueServerIdentity = GetenvWithDefault("OPAQUE_SERVER_IDENTITY", "opaque.authorizz.com")
var OpaqueOPRFSeed = MustGetenvBase64("OPAQUE_OPRF_SEED")
var OpaquePrivateKey = MustGetenvBase64("OPAQUE_PRIVATE_KEY")
var OpaquePublicKey = MustGetenvBase64("OPAQUE_PUBLIC_KEY")
