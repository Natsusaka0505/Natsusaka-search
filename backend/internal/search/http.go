package search

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"natsusaka-search/internal/config"
	"natsusaka-search/internal/corpus"
	"natsusaka-search/internal/embedding"
	"natsusaka-search/internal/es"
)

type Result struct {
	ChunkID string   `json:"chunk_id"`
	DocID   string   `json:"doc_id"`
	Kind    string   `json:"kind"`
	Locale  string   `json:"locale"`
	Title   string   `json:"title"`
	Section string   `json:"section"`
	Tags    []string `json:"tags"`
	URL     string   `json:"url"`
	Source  string   `json:"source"`
	Number  int      `json:"chunk_no"`
	Excerpt string   `json:"excerpt"`
	Score   float64  `json:"score"`
}

type Lab struct {
	Index        es.IndexInfo `json:"index"`
	Analyzer     string       `json:"analyzer"`
	Tokens       []es.Token   `json:"tokens"`
	Lexical      []Result     `json:"lexical"`
	Vector       []Result     `json:"vector"`
	Fusion       []Fused      `json:"fusion"`
	VectorStatus string       `json:"vector_status"`
	RankConstant int          `json:"rank_constant"`
	Window       int          `json:"window"`
}

type Handler struct {
	Config config.Config
	ES     *es.Client
	Model  *embedding.Client
}

func (h Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/health", h.health)
	mux.HandleFunc("GET /api/search", h.search)
	mux.HandleFunc("GET /api/lab", h.lab)
	mux.HandleFunc("GET /api/explain", h.explain)
	mux.HandleFunc("GET /api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "找不到 API。")
	})
}

func (h Handler) health(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if err := h.ES.Ping(ctx); err != nil {
		log.Printf("Elasticsearch health: %v", err)
		writeError(w, http.StatusServiceUnavailable, "無法連線 Elasticsearch。")
		return
	}
	indices := make(map[string]es.IndexInfo)
	for _, strategy := range []string{"section", "document"} {
		info, err := h.ES.Info(ctx, h.Config.Alias(strategy))
		if err == nil {
			indices[strategy] = info
		} else if !es.HasStatus(err, http.StatusNotFound) {
			h.upstreamError(w, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ready", "indices": indices})
}

func (h Handler) search(w http.ResponseWriter, r *http.Request) {
	q, strategy, err := parseQuery(r, h.Config.Search.ResultSize)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	hits, err := h.ES.Lexical(r.Context(), h.Config.Alias(strategy), q, true)
	if err != nil {
		h.upstreamError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"results": results(hits)})
}

func (h Handler) lab(w http.ResponseWriter, r *http.Request) {
	q, strategy, err := parseQuery(r, h.Config.Search.RRFWindow)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	q.Size, err = integer(r, "window", h.Config.Search.RRFWindow, 1, config.MaxRRFWindow)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	constant, err := integer(r, "rank_constant", h.Config.Search.RRFRankConstant, 1, config.MaxRRFRankConstant)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctx := r.Context()
	info, err := h.ES.Info(ctx, h.Config.Alias(strategy))
	if err != nil {
		h.upstreamError(w, err)
		return
	}
	// Pin both candidate requests to one generation if an import switches the alias.
	lexical, err := h.ES.Lexical(ctx, info.Name, q, false)
	if err != nil {
		h.upstreamError(w, err)
		return
	}
	tokens, err := h.ES.Analyze(ctx, info.Name, q)
	if err != nil {
		h.upstreamError(w, err)
		return
	}
	response := Lab{
		Index: info, Analyzer: q.Analyzer(), Tokens: tokens, Lexical: results(lexical),
		Vector: []Result{}, Fusion: []Fused{}, VectorStatus: "not_indexed", RankConstant: constant, Window: q.Size,
	}
	switch {
	case info.Dimensions == 0:
	case info.Model != h.Model.Model || info.Dimensions != h.Model.Dimensions:
		response.VectorStatus = "model_mismatch"
	default:
		vector, err := h.Model.Query(ctx, q.Text)
		if err == nil {
			var hits []es.Hit
			hits, err = h.ES.Vector(ctx, info.Name, q, vector)
			if err == nil {
				response.VectorStatus = "ready"
				response.Vector = results(hits)
				response.Fusion = Fuse(lexical, hits, constant)
			}
		}
		if err != nil {
			log.Printf("vector retrieval: %v", err)
			response.VectorStatus = "unavailable"
		}
	}
	writeJSON(w, http.StatusOK, response)
}

func (h Handler) explain(w http.ResponseWriter, r *http.Request) {
	q, strategy, err := parseQuery(r, h.Config.Search.ResultSize)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	params := r.URL.Query()
	id := params.Get("id")
	if id == "" || len(id) > 512 || strings.ContainsAny(id, "\r\n") {
		writeError(w, http.StatusBadRequest, "需要有效的 chunk ID。")
		return
	}
	index := h.Config.Alias(strategy)
	if generation := params.Get("index"); generation != "" {
		if !strings.HasPrefix(generation, index+"-") || len(generation) > 120 ||
			strings.ContainsFunc(generation, func(c rune) bool {
				return !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-')
			}) {
			writeError(w, http.StatusBadRequest, "無效的索引版本。")
			return
		}
		index = generation
	}
	detail, err := h.ES.Explain(r.Context(), index, id, q)
	if es.HasStatus(err, http.StatusNotFound) {
		writeError(w, http.StatusNotFound, "找不到索引或這個 chunk。")
		return
	}
	if err != nil {
		h.upstreamError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func parseQuery(r *http.Request, size int) (es.Query, string, error) {
	p := r.URL.Query()
	q := es.Query{Text: strings.TrimSpace(p.Get("q")), Mode: p.Get("mode"), Kind: p.Get("kind"), Locale: p.Get("locale"), Size: size}
	strategy := p.Get("strategy")
	if strategy == "" {
		strategy = "section"
	}
	if q.Mode == "" {
		q.Mode = "keyword"
	}
	if q.Text == "" || utf8.RuneCountInString(q.Text) > 300 {
		return q, strategy, fmt.Errorf("查詢需介於 1 到 300 字。")
	}
	if !corpus.ValidStrategy(strategy) ||
		(q.Mode != "keyword" && q.Mode != "synonym") ||
		(q.Kind != "" && q.Kind != "posts" && q.Kind != "works") ||
		(q.Locale != "" && q.Locale != "zh" && q.Locale != "en") {
		return q, strategy, fmt.Errorf("搜尋模式、索引策略或篩選條件無效。")
	}
	return q, strategy, nil
}

func integer(r *http.Request, name string, fallback, lower, upper int) (int, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < lower || value > upper {
		return 0, fmt.Errorf("%s 需介於 %d 到 %d。", name, lower, upper)
	}
	return value, nil
}

func results(hits []es.Hit) []Result {
	items := make([]Result, 0, len(hits))
	for _, hit := range hits {
		items = append(items, result(hit))
	}
	return items
}

func result(hit es.Hit) Result {
	c := hit.Chunk
	excerpt := hit.Highlight
	if excerpt == "" {
		const excerptSize = 230
		plain := []rune(c.Content)
		excerpt = c.Content
		if len(plain) > excerptSize {
			excerpt = strings.TrimSpace(string(plain[:excerptSize])) + "…"
		}
	}
	return Result{
		ChunkID: hit.ID, DocID: c.DocumentID, Kind: c.Kind, Locale: c.Locale, Title: c.Title, Section: c.Section,
		Tags: c.Tags, URL: c.URL, Source: c.Source, Number: c.Number, Excerpt: excerpt, Score: hit.Score,
	}
}

func (h Handler) upstreamError(w http.ResponseWriter, err error) {
	if es.HasStatus(err, http.StatusNotFound) {
		writeError(w, http.StatusNotFound, "這個策略尚未匯入索引。請先執行匯入指令。")
		return
	}
	log.Printf("search upstream error: %v", err)
	writeError(w, http.StatusBadGateway, "Elasticsearch 查詢失敗。請查看 Go API 的終端機輸出。")
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("write API response: %v", err)
	}
}
