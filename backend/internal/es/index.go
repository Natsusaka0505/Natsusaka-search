package es

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"natsusaka-search/internal/corpus"
)

//go:embed synonyms.txt
var rules string

type IndexInfo struct {
	Name       string  `json:"index"`
	Model      string  `json:"model"`
	Dimensions int     `json:"dimensions"`
	Strategy   string  `json:"strategy"`
	MaxChars   int     `json:"max_chars"`
	Documents  int     `json:"docs"`
	Chunks     int     `json:"chunks"`
	K1         float64 `json:"bm25_k1"`
	B          float64 `json:"bm25_b"`
}

func (c *Client) CreateIndex(ctx context.Context, name string, info IndexInfo) error {
	analyzer := func(filters ...string) map[string]any {
		return map[string]any{"type": "custom", "tokenizer": "standard", "filter": filters}
	}
	baseFilters := []string{"cjk_width", "lowercase", "cjk_bigram"}
	analysis := map[string]any{
		"analyzer": map[string]any{
			"blog_text":     analyzer(baseFilters...),
			"blog_synonyms": analyzer(append(baseFilters, "blog_synonym_filter")...),
		},
		"filter": map[string]any{
			"blog_synonym_filter": map[string]any{
				"type": "synonym_graph", "lenient": false,
				"synonyms": strings.Split(strings.TrimSpace(rules), "\n"),
			},
		},
	}
	text := map[string]any{"type": "text", "analyzer": "blog_text", "similarity": "blog_bm25"}
	keyword := map[string]string{"type": "keyword"}
	storedOnly := map[string]any{"type": "keyword", "index": false, "doc_values": false}
	fields := map[string]any{
		"chunk_id": keyword, "doc_id": keyword, "kind": keyword, "locale": keyword, "slug": keyword,
		"title": text, "section": text, "content": text,
		"tags":      map[string]any{"type": "keyword", "fields": map[string]any{"search": text}},
		"published": map[string]string{"type": "date", "format": "strict_date"},
		"url":       storedOnly, "source": storedOnly, "chunk_no": map[string]string{"type": "integer"},
	}
	if info.Dimensions > 0 {
		fields["embedding"] = map[string]any{
			"type": "dense_vector", "dims": info.Dimensions, "index": true, "similarity": "cosine",
		}
	}
	mapping := map[string]any{"dynamic": "strict", "_meta": info, "properties": fields}
	settings := map[string]any{
		"number_of_shards": c.index.Shards, "number_of_replicas": c.index.Replicas, "analysis": analysis,
		"similarity": map[string]any{"blog_bm25": map[string]any{"type": "BM25", "k1": info.K1, "b": info.B}},
	}
	body := map[string]any{"settings": settings, "mappings": mapping}
	return c.request(ctx, http.MethodPut, fieldPath(name, ""), body, nil)
}

func (c *Client) Info(ctx context.Context, alias string) (IndexInfo, error) {
	var indices map[string]struct {
		Mappings struct {
			Meta IndexInfo `json:"_meta"`
		} `json:"mappings"`
	}
	if err := c.request(ctx, http.MethodGet, fieldPath(alias, "/_mapping"), nil, &indices); err != nil {
		return IndexInfo{}, err
	}
	if len(indices) != 1 {
		return IndexInfo{}, fmt.Errorf("expected one index behind %s; got %d", alias, len(indices))
	}
	for name, state := range indices {
		info := state.Mappings.Meta
		info.Name = name
		return info, nil
	}
	return IndexInfo{}, errors.New("missing index mapping")
}

func (c *Client) Bulk(ctx context.Context, index string, chunks []corpus.Chunk) error {
	var body bytes.Buffer
	write := json.NewEncoder(&body)
	for _, chunk := range chunks {
		if err := write.Encode(map[string]any{"index": map[string]string{"_id": chunk.ID}}); err != nil {
			return err
		}
		if err := write.Encode(chunk); err != nil {
			return err
		}
	}
	var response struct {
		Errors bool `json:"errors"`
		Items  []struct {
			Index struct {
				ID     string `json:"_id"`
				Status int    `json:"status"`
				Error  struct {
					Reason string `json:"reason"`
				} `json:"error"`
			} `json:"index"`
		} `json:"items"`
	}
	if err := c.request(ctx, http.MethodPost, fieldPath(index, "/_bulk"), &body, &response); err != nil {
		return err
	}
	if len(response.Items) != len(chunks) {
		return fmt.Errorf("Elasticsearch acknowledged %d of %d bulk items", len(response.Items), len(chunks))
	}
	if response.Errors {
		for _, item := range response.Items {
			if item.Index.Status >= 300 {
				return fmt.Errorf("index chunk %s (HTTP %d): %s", item.Index.ID, item.Index.Status, item.Index.Error.Reason)
			}
		}
		return errors.New("Elasticsearch bulk response reported errors")
	}
	return nil
}

func (c *Client) Publish(ctx context.Context, index, alias string) error {
	if err := c.request(ctx, http.MethodPost, fieldPath(index, "/_refresh"), nil, nil); err != nil {
		return err
	}
	actions := []map[string]any{
		{"remove": map[string]any{"index": alias + "-*", "alias": alias, "must_exist": false}},
		{"add": map[string]string{"index": index, "alias": alias}},
	}
	var response struct {
		Acknowledged bool `json:"acknowledged"`
		Errors       bool `json:"errors"`
		Actions      []struct {
			Status int `json:"status"`
			Error  struct {
				Type string `json:"type"`
			} `json:"error"`
		} `json:"action_results"`
	}
	if err := c.request(ctx, http.MethodPost, "/_aliases", map[string]any{"actions": actions}, &response); err != nil {
		return err
	}
	// On first import the alias has no old target. Elasticsearch reports a 404
	// for the removal even though the addition succeeded in the same update.
	firstPublish := len(response.Actions) == 2 &&
		response.Actions[0].Status == http.StatusNotFound &&
		response.Actions[0].Error.Type == "aliases_not_found_exception" &&
		response.Actions[1].Status == http.StatusOK
	if !response.Acknowledged || (response.Errors && !firstPublish) {
		return fmt.Errorf("Elasticsearch reported an incomplete alias update for %s", alias)
	}
	return nil
}
