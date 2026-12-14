//Request structs, parsing and validation

package gateway

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Request struct {
	Model     string    `json:"model"`
	Messages  []Message `json:"messages"`
	MaxTokens *int      `json:"max_tokens"`
}

func parseRequest(r *http.Request) (Request, []byte, error) {
	var req Request

	body, err := io.ReadAll(r.Body)
	if err != nil {
		return req, nil, errors.New("failed to read request body")
	}

	if err := json.Unmarshal(body, &req); err != nil {
		return req, nil, errors.New("invalid JSON request")
	}

	if req.Model == "" {
		return req, nil, errors.New("model is required")
	}

	return req, body, nil
}
