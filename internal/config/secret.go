package config

import (
	"errors"
	"fmt"
	"os"
)

type SecretRef string

func (s SecretRef) Resolve() (string, error) {
	if s == "" {
		return "", errors.New("empty secret reference")
	}
	v := os.Getenv(string(s))
	if v == "" {
		return "", fmt.Errorf("environment variable %q is not set or empty", string(s))
	}
	return v, nil
}
