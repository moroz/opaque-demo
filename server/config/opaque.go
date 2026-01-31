package config

import (
	"github.com/bytemare/ecc"
	"github.com/bytemare/opaque"
)

func BuildServerConfiguration(identity string, seed, priv, pub []byte) (*opaque.Server, error) {
	conf := opaque.DefaultConfiguration()
	server, err := conf.Server()
	if err != nil {
		return nil, err
	}

	privKey := ecc.Ristretto255Sha512.NewScalar()
	if err := privKey.Decode(priv); err != nil {
		return nil, err
	}

	if err := server.SetKeyMaterial(&opaque.ServerKeyMaterial{
		PrivateKey:     privKey,
		PublicKeyBytes: pub,
		OPRFGlobalSeed: seed,
		Identity:       []byte(identity),
	}); err != nil {
		return nil, err
	}

	return server, nil
}

func DefaultOpaqueServer() (*opaque.Server, error) {
	return BuildServerConfiguration(OpaqueServerIdentity, OpaqueOPRFSeed, OpaquePrivateKey, OpaquePublicKey)
}
