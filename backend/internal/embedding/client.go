package embedding

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"natsusaka-search/internal/config"
)

type Client struct {
	endpoint         string
	Model            string
	Dimensions       int
	queryInstruction string
	http             *http.Client
}

func New(cfg config.Embedding) *Client {
	return &Client{
		endpoint: cfg.URL, Model: cfg.Model, Dimensions: cfg.Dimensions,
		queryInstruction: cfg.QueryInstruction, http: &http.Client{Timeout: cfg.Timeout},
	}
}

func (c *Client) Query(ctx context.Context, query string) ([]float32, error) {
	if strings.HasPrefix(strings.ToLower(c.Model), "qwen3-embedding:") {
		query = "Instruct: " + c.queryInstruction + "\nQuery: " + query
	}
	vectors, err := c.Embed(ctx, []string{query})
	if err != nil {
		return nil, err
	}
	return vectors[0], nil
}

func (c *Client) Embed(ctx context.Context, input []string) ([][]float32, error) {
	body, err := json.Marshal(map[string]any{
		"model": c.Model, "input": input, "encoding_format": "float",
	})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint+"/v1/embeddings", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("connect to embedding service: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		detail, _ := io.ReadAll(io.LimitReader(res.Body, 1024))
		return nil, fmt.Errorf("embedding service %s: %s", res.Status, strings.TrimSpace(string(detail)))
	}

	var payload struct {
		Data []struct {
			Index int       `json:"index"`
			Value []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode embedding response: %w", err)
	}
	if len(payload.Data) != len(input) {
		return nil, fmt.Errorf("embedding service returned %d vectors for %d texts", len(payload.Data), len(input))
	}
	vectors := make([][]float32, len(input))
	for _, item := range payload.Data {
		i, v := item.Index, item.Value
		if i < 0 || i >= len(vectors) || vectors[i] != nil {
			return nil, fmt.Errorf("unexpected response index for embedding: %d", i)
		}
		if len(v) != c.Dimensions {
			return nil, fmt.Errorf("vector %d has %d dimensions; expected %d", i+1, len(v), c.Dimensions)
		}
		nonzero := false
		for _, value := range v {
			nonzero = nonzero || value != 0
		}
		if !nonzero {
			return nil, fmt.Errorf("embedding service returned a zero vector for input %d", i+1)
		}
		vectors[i] = v
	}
	return vectors, nil
}
