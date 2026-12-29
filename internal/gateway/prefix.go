package gateway

import (
	"crypto/sha256"

	"encoding/json"
)

// identify whether a request contains a usable prefix and generate its hash
func generatePrefixKey(req Request) ([32]byte, bool) {
	if len(req.Messages) == 0 || req.Messages[0].Role != "system" {
		return [32]byte{}, false
	}

	data, err := json.Marshal([]string{
		req.Model,
		req.Messages[0].Content,
	})

	if err != nil {
		return [32]byte{}, false
	}

	hash := sha256.Sum256(data)
	return hash, true

}
