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
	Stream    bool      `json:"stream"`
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

	//checking if req contains max_token, if not we add the defualt

	if req.MaxTokens == nil {
		defaultTokens := 512
		req.MaxTokens = &defaultTokens

		var payload map[string]json.RawMessage

		if err = json.Unmarshal(body, &payload); err != nil {
			return req, nil, errors.New("invalid JSON request")
		}
		payload["max_tokens"], err = json.Marshal(defaultTokens)
		if err != nil {
			return req, nil, err
		}

		if body, err = json.Marshal(payload); err != nil {
			return req, nil, errors.New("Error marshalling")
		}
	}

	if *req.MaxTokens <= 0 {
		return req, nil, errors.New("max_tokens must be positive")
	}

	return req, body, nil
}
