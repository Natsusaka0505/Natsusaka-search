package config

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTP          HTTP
	Elasticsearch Elasticsearch
	Embedding     Embedding
	Import        Import
	Search        Search
	IndexPrefix   string
}

type HTTP struct {
	Addr              string
	WebDir            string
	ReadHeaderTimeout time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration
}

type Elasticsearch struct {
	URL      string
	Timeout  time.Duration
	Shards   int
	Replicas int
}

type Embedding struct {
	URL              string
	Model            string
	Dimensions       int
	Timeout          time.Duration
	QueryInstruction string
}

type Import struct {
	Source            string
	BaseURL           string
	Strategy          string
	MaxChars          int
	BatchSize         int
	DocumentBatchSize int
	BM25K1            float64
	BM25B             float64
}

type Search struct {
	ResultSize             int
	TitleBoost             float64
	SectionBoost           float64
	TagsBoost              float64
	ContentBoost           float64
	TieBreaker             float64
	KNNMinCandidates       int
	KNNCandidateMultiplier int
	RRFWindow              int
	RRFRankConstant        int
}

const MaxRRFWindow = 30
const MaxRRFRankConstant = 1000

func Load() (Config, error) {
	workingDir, err := os.Getwd()
	if err != nil {
		return Config{}, err
	}
	project := ""
	if executable, err := os.Executable(); err == nil {
		project = findProject(filepath.Dir(executable))
	}
	if project == "" {
		project = findProject(workingDir)
	}
	if project == "" {
		project = workingDir
	}
	return load(project, os.LookupEnv)
}

func findProject(dir string) string {
	for {
		if data, err := os.ReadFile(filepath.Join(dir, "backend", "go.mod")); err == nil {
			for _, line := range strings.Split(string(data), "\n") {
				fields := strings.Fields(line)
				if len(fields) >= 2 && fields[0] == "module" && fields[1] == "natsusaka-search" {
					return dir
				}
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func load(project string, lookup func(string) (string, bool)) (Config, error) {
	path := filepath.Join(project, ".env")
	file, err := godotenv.Read(path)
	if err != nil && !os.IsNotExist(err) {
		// A dotenv parse error can contain the contents of the offending line.
		return Config{}, fmt.Errorf("cannot read %s: check file permissions and dotenv syntax", path)
	}
	v := values{project: project, file: file, lookup: lookup}
	cfg := Config{
		HTTP: HTTP{
			Addr:              v.text("SEARCH_HTTP_ADDR", "127.0.0.1:8080"),
			WebDir:            v.path("SEARCH_WEB_DIR", "frontend/dist"),
			ReadHeaderTimeout: v.duration("SEARCH_HTTP_READ_HEADER_TIMEOUT", 5*time.Second),
			WriteTimeout:      v.duration("SEARCH_HTTP_WRITE_TIMEOUT", 4*time.Minute),
			IdleTimeout:       v.duration("SEARCH_HTTP_IDLE_TIMEOUT", time.Minute),
			ShutdownTimeout:   v.duration("SEARCH_HTTP_SHUTDOWN_TIMEOUT", 5*time.Second),
		},
		Elasticsearch: Elasticsearch{
			URL:      strings.TrimRight(v.text("SEARCH_ES_URL", "http://127.0.0.1:9201"), "/"),
			Timeout:  v.duration("SEARCH_ES_TIMEOUT", 35*time.Second),
			Shards:   v.integer("SEARCH_ES_SHARDS", 1, 1, 1024),
			Replicas: v.integer("SEARCH_ES_REPLICAS", 0, 0, math.MaxInt),
		},
		Embedding: Embedding{
			URL:              strings.TrimRight(v.text("SEARCH_EMBEDDING_URL", "http://127.0.0.1:11435"), "/"),
			Model:            v.text("SEARCH_EMBEDDING_MODEL", "qwen3-embedding:0.6b"),
			Dimensions:       v.integer("SEARCH_EMBEDDING_DIMS", 1024, 1, 4096),
			Timeout:          v.duration("SEARCH_EMBEDDING_TIMEOUT", 3*time.Minute),
			QueryInstruction: v.text("SEARCH_EMBEDDING_QUERY_INSTRUCTION", "Given a search query, retrieve relevant passages from a technical blog or project portfolio"),
		},
		Import: Import{
			Source:            v.path("SEARCH_IMPORT_SOURCE", "../Natsusaka-blog"),
			BaseURL:           v.text("SEARCH_IMPORT_BASE_URL", "https://natsusaka.dev"),
			Strategy:          v.text("SEARCH_IMPORT_STRATEGY", "section"),
			MaxChars:          v.integer("SEARCH_IMPORT_MAX_CHARS", 950, 1, math.MaxInt),
			BatchSize:         v.integer("SEARCH_IMPORT_BATCH_SIZE", 8, 1, math.MaxInt),
			DocumentBatchSize: v.integer("SEARCH_IMPORT_DOCUMENT_BATCH_SIZE", 1, 1, math.MaxInt),
			BM25K1:            v.decimal("SEARCH_BM25_K1", 1.2, 0, math.MaxFloat32),
			BM25B:             v.decimal("SEARCH_BM25_B", 0.75, 0, 1),
		},
		Search: Search{
			ResultSize:             v.integer("SEARCH_RESULT_SIZE", 10, 1, 10000),
			TitleBoost:             v.decimal("SEARCH_BM25_TITLE_BOOST", 3, 0, math.MaxFloat32),
			SectionBoost:           v.decimal("SEARCH_BM25_SECTION_BOOST", 2, 0, math.MaxFloat32),
			TagsBoost:              v.decimal("SEARCH_BM25_TAGS_BOOST", 2, 0, math.MaxFloat32),
			ContentBoost:           v.decimal("SEARCH_BM25_CONTENT_BOOST", 1, 0, math.MaxFloat32),
			TieBreaker:             v.decimal("SEARCH_BM25_TIE_BREAKER", 0.15, 0, 1),
			KNNMinCandidates:       v.integer("SEARCH_KNN_MIN_CANDIDATES", 50, 1, 10000),
			KNNCandidateMultiplier: v.integer("SEARCH_KNN_CANDIDATE_MULTIPLIER", 4, 1, 10000/MaxRRFWindow),
			RRFWindow:              v.integer("SEARCH_RRF_WINDOW", 8, 1, MaxRRFWindow),
			RRFRankConstant:        v.integer("SEARCH_RRF_RANK_CONSTANT", 60, 1, MaxRRFRankConstant),
		},
		IndexPrefix: v.text("SEARCH_INDEX_PREFIX", "natsusaka-search"),
	}
	prefix := cfg.IndexPrefix
	if prefix[0] < 'a' || prefix[0] > 'z' ||
		strings.ContainsFunc(prefix, func(c rune) bool {
			return !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-')
		}) || len(prefix) > 64 {
		v.invalid("SEARCH_INDEX_PREFIX", "must start with a lowercase letter and use lowercase letters, digits or hyphens (max 64)")
	}
	if v.err != nil {
		return Config{}, v.err
	}
	return cfg, nil
}

func (c Config) Alias(strategy string) string {
	return c.IndexPrefix + "-" + strategy
}
