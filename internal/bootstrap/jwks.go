package bootstrap

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
)

func checkKey(data []byte, kid string) error {
	var set struct {
		Keys []struct{ Kid, Kty, Use, Alg, N, E string }
	}
	if json.Unmarshal(data, &set) != nil || len(set.Keys) != 1 {
		return errors.New("expected one public JWK")
	}
	k := set.Keys[0]
	n, err := base64.RawURLEncoding.DecodeString(k.N)
	if err != nil || new(big.Int).SetBytes(n).BitLen() != 3072 {
		return errors.New("invalid RSA modulus")
	}
	if k.E != "AQAB" || k.Kty != "RSA" {
		return errors.New("invalid RSA public key")
	}
	if k.Use != "sig" || k.Alg != "RS256" || k.Kid != kid {
		return errors.New("unexpected signing key")
	}

	return nil
}
