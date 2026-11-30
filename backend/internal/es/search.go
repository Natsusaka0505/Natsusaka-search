package es

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"

	"natsusaka-search/internal/corpus"
)

const HighlightOpen = "\ue000"
const HighlightClose = "\ue001"

type Query struct {
	Text   string
	Mode   string
	Kind   string
	Locale string
	Size   int
}

type Hit struct {
	ID        string
	Score     float64
	Chunk     corpus.Chunk
	Highlight string
}

type Token struct {
	Text     string `json:"token"`
	Position int    `json:"position"`
}

func (q Query) Analyzer() string {
	if q.Mode == "synonym" {
		return "blog_synonyms"
	}
	return "blog_text"
}

func (q Query) filters() []map[string]any {
	var filters []map[string]any
	if q.Kind != "" {
		filters = append(filters, map[string]any{"term": map[string]string{"kind": q.Kind}})
	}
	if q.Locale != "" {
		filters = append(filters, map[string]any{"term": map[string]string{"locale": q.Locale}})
	}
	return filters
}

func (c *Client) lexicalQuery(q Query) map[string]any {
	boost := func(field string, value float64) string {
		if value == 1 {
			return field
		}
		return field + "^" + strconv.FormatFloat(value, 'f', -1, 64)
	}
	settings := c.ranking
	fields := []string{
		boost("title", settings.TitleBoost),
		boost("section", settings.SectionBoost),
		boost("tags.search", settings.TagsBoost),
		boost("content", settings.ContentBoost),
	}
	match := map[string]any{"multi_match": map[string]any{
		"query": q.Text, "fields": fields,
		"type": "best_fields", "tie_breaker": settings.TieBreaker, "analyzer": q.Analyzer(),
	}}
	if filters := q.filters(); len(filters) > 0 {
		return map[string]any{"bool": map[string]any{"must": match, "filter": filters}}
	}
	return match
}

func (c *Client) Lexical(ctx context.Context, index string, q Query, collapse bool) ([]Hit, error) {
	body := map[string]any{
		"query": c.lexicalQuery(q), "size": q.Size, "_source": map[string]any{"excludes": []string{"embedding"}},
		"highlight": map[string]any{
			"pre_tags": []string{HighlightOpen}, "post_tags": []string{HighlightClose},
			"fields": map[string]any{"content": map[string]int{"fragment_size": 190, "number_of_fragments": 1}},
		},
	}
	if collapse {
		body["collapse"] = map[string]string{"field": "doc_id"}
	}
	return c.search(ctx, index, body)
}

func (c *Client) Vector(ctx context.Context, index string, q Query, vector []float32) ([]Hit, error) {
	knn := map[string]any{
		"field": "embedding", "query_vector": vector, "k": q.Size,
		"num_candidates": max(c.ranking.KNNMinCandidates, q.Size*c.ranking.KNNCandidateMultiplier),
	}
	if filters := q.filters(); len(filters) > 0 {
		knn["filter"] = filters
	}
	body := map[string]any{
		"knn": knn, "size": q.Size, "_source": map[string]any{"excludes": []string{"embedding"}},
	}
	return c.search(ctx, index, body)
}

func (c *Client) search(ctx context.Context, index string, body map[string]any) ([]Hit, error) {
	var response struct {
		Hits struct {
			Hits []struct {
				ID        string              `json:"_id"`
				Score     float64             `json:"_score"`
				Source    corpus.Chunk        `json:"_source"`
				Highlight map[string][]string `json:"highlight"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err := c.request(ctx, http.MethodPost, fieldPath(index, "/_search"), body, &response); err != nil {
		return nil, err
	}
	hits := make([]Hit, 0, len(response.Hits.Hits))
	for _, raw := range response.Hits.Hits {
		hit := Hit{ID: raw.ID, Score: raw.Score, Chunk: raw.Source}
		if fragments := raw.Highlight["content"]; len(fragments) > 0 {
			hit.Highlight = fragments[0]
		}
		hits = append(hits, hit)
	}
	return hits, nil
}

func (c *Client) Analyze(ctx context.Context, index string, q Query) ([]Token, error) {
	var response struct {
		Tokens []Token `json:"tokens"`
	}
	req := map[string]string{"analyzer": q.Analyzer(), "text": q.Text}
	err := c.request(ctx, http.MethodPost, fieldPath(index, "/_analyze"), req, &response)
	return response.Tokens, err
}

func (c *Client) Explain(ctx context.Context, index, id string, q Query) (json.RawMessage, error) {
	var response json.RawMessage
	req := map[string]any{"query": c.lexicalQuery(q)}
	err := c.request(ctx, http.MethodPost, fieldPath(index, "/_explain/"+url.PathEscape(id)), req, &response)
	return response, err
}
