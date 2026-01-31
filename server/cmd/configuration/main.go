package main

import (
	"encoding/base64"
	"fmt"
	"log"

	"github.com/bytemare/ecc"
	"github.com/bytemare/opaque"
)

func printValue(name string, value []byte) {
	fmt.Printf("%v = \"%v\"\n", name, base64.StdEncoding.EncodeToString(value))
}

func main() {
	defaultConf := opaque.DefaultConfiguration()
	oprfSeed := defaultConf.GenerateOPRFSeed()
	priv, pub := defaultConf.KeyGen()

	if oprfSeed == nil || priv == nil || pub == nil {
		log.Fatal("Failed to generate keys")
	}

	reconstructed := ecc.Ristretto255Sha512.NewScalar()
	if err := reconstructed.Decode(priv.Encode()); err != nil || !reconstructed.Equal(priv) {
		log.Fatal("Failed to reconstruct private key after encoding")
	}

	reconstructedPub := ecc.Ristretto255Sha512.NewElement()
	if err := reconstructedPub.Decode(pub.Encode()); err != nil || !reconstructedPub.Equal(pub) {
		log.Fatal("Failed to reconstruct public key after encoding")
	}

	printValue("OPAQUE_OPRF_SEED", oprfSeed)
	printValue("OPAQUE_PRIVATE_KEY", priv.Encode())
	printValue("OPAQUE_PUBLIC_KEY", pub.Encode())
}
