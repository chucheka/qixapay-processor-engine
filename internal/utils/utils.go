package utils

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

func GenerateRRN(length int) (string, error) {
	if length <= 0 {
		return "", fmt.Errorf("length must be positive")
	}

	rrn := make([]byte, length)
	for i := 0; i < length; i++ {
		num, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		rrn[i] = byte('0' + num.Int64())
	}
	return string(rrn), nil
}
