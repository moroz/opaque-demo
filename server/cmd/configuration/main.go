package main

import (
	"encoding/base64"
	"fmt"
	"log"

	"github.com/bytemare/opaque"
)

func printValue(name string, value []byte) {
	fmt.Printf("export %v=%v\n", name, base64.StdEncoding.EncodeToString(value))
}

func main() {
	defaultConf := opaque.DefaultConfiguration()
	oprfSeed := defaultConf.GenerateOPRFSeed()
	priv, pub := defaultConf.KeyGen()

	if oprfSeed == nil || priv == nil || pub == nil {
		log.Fatal("Failed to generate keys")
	}

	printValue("OPAQUE_OPRF_SEED", oprfSeed)
}
