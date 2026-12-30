package secret

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/sha256"
	"errors"
)

type Box struct {
	cipher.AEAD
}

func NewBox(key, purpose string) (Box, error) {
	if len(key) < 32 {
		return Box{}, errors.New("SECRET_KEY needs at least 32 characters, e.g. from openssl rand -base64 32")
	}

	derived, err := hkdf.Key(sha256.New, []byte(key), nil, purpose, 32)
	if err != nil {
		return Box{}, err
	}

	block, err := aes.NewCipher(derived)
	if err != nil {
		return Box{}, err
	}

	aead, err := cipher.NewGCMWithRandomNonce(block)
	return Box{aead}, err
}

func (b Box) Seal(secret string) []byte {
	if secret == "" {
		return nil
	}

	return b.AEAD.Seal(nil, nil, []byte(secret), nil)
}

func (b Box) Open(sealed []byte) (string, error) {
	if sealed == nil {
		return "", nil
	}

	secret, err := b.AEAD.Open(nil, nil, sealed, nil)
	if err != nil {
		return "", errors.New("the saved credentials cannot be read with this SECRET_KEY")
	}

	return string(secret), nil
}
