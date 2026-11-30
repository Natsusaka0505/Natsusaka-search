package es

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"natsusaka-search/internal/config"
)

type Client struct {
	index   config.Elasticsearch
	ranking config.Search
	http    *http.Client
}

func New(index config.Elasticsearch, ranking config.Search) *Client {
	return &Client{index: index, ranking: ranking, http: &http.Client{Timeout: index.Timeout}}
}

type Error struct {
	Status int
	Reason string
}

func (e *Error) Error() string {
	return fmt.Sprintf("Elasticsearch HTTP %d: %s", e.Status, e.Reason)
}

func HasStatus(err error, status int) bool {
	var e *Error
	return errors.As(err, &e) && e.Status == status
}

func (c *Client) Ping(ctx context.Context) error {
	return c.request(ctx, http.MethodGet, "/", nil, nil)
}

func (c *Client) request(ctx context.Context, method, path string, payload, result any) error {
	var body io.Reader
	contentType := "application/json"
	switch value := payload.(type) {
	case nil:
	case *bytes.Buffer:
		body = value
		contentType = "application/x-ndjson"
	default:
		data, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.index.URL+path, body)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", contentType)
	}
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("connect to Elasticsearch: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		data, _ := io.ReadAll(io.LimitReader(res.Body, 8192))
		var message struct {
			Error struct {
				Reason string `json:"reason"`
			} `json:"error"`
		}
		_ = json.Unmarshal(data, &message)
		if message.Error.Reason == "" {
			message.Error.Reason = res.Status
		}
		return &Error{res.StatusCode, message.Error.Reason}
	}
	if result == nil {
		_, err := io.Copy(io.Discard, res.Body)
		return err
	}
	if err := json.NewDecoder(res.Body).Decode(result); err != nil {
		return fmt.Errorf("decode Elasticsearch response for %s: %w", path, err)
	}
	return nil
}

func fieldPath(index string, suffix string) string {
	return "/" + strings.TrimPrefix(index, "/") + suffix
}
