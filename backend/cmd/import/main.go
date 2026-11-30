package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"os/signal"
	"time"

	"natsusaka-search/internal/config"
	"natsusaka-search/internal/corpus"
	"natsusaka-search/internal/embedding"
	"natsusaka-search/internal/es"
)

func main() {
	log.SetFlags(0)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	options := corpus.Options{}
	flag.StringVar(&options.Root, "source", cfg.Import.Source, "root directory of the Natsusaka-blog checkout")
	flag.StringVar(&options.BaseURL, "base-url", cfg.Import.BaseURL, "public blog URL used in result cards")
	flag.StringVar(&options.Strategy, "strategy", cfg.Import.Strategy, "section or document")
	flag.IntVar(&options.MaxChars, "max-chars", cfg.Import.MaxChars, "max Unicode code points per section chunk")
	dryRun := flag.Bool("dry-run", false, "print resulting chunks as NDJSON without contacting Elasticsearch or the embedding service")
	lexicalOnly := flag.Bool("lexical-only", false, "index text only, for the BM25 and synonym exercises")
	k1 := flag.Float64("bm25-k1", cfg.Import.BM25K1, "BM25 term-frequency saturation")
	b := flag.Float64("bm25-b", cfg.Import.BM25B, "BM25 length normalization (0 to 1)")
	flag.Parse()
	if math.IsNaN(*k1) || *k1 < 0 || *k1 > math.MaxFloat32 || math.IsNaN(*b) || *b < 0 || *b > 1 {
		return errors.New("BM25 k1 must be a nonnegative finite float32 and b must be between 0 and 1")
	}

	chunks, err := corpus.Read(options)
	if err != nil {
		return err
	}
	if len(chunks) == 0 {
		return errors.New("source has no visible searchable documents; import aborted")
	}
	docs := make(map[string]struct{})
	for _, chunk := range chunks {
		docs[chunk.DocumentID] = struct{}{}
	}
	log.Printf("strategy=%s · %d documents · %d chunks", options.Strategy, len(docs), len(chunks))
	if *dryRun {
		return printChunks(os.Stdout, chunks)
	}

	client := es.New(cfg.Elasticsearch, cfg.Search)
	alias := cfg.Alias(options.Strategy)
	index := fmt.Sprintf("%s-%d", alias, time.Now().UnixNano())
	info := es.IndexInfo{Strategy: options.Strategy, Documents: len(docs), Chunks: len(chunks), K1: *k1, B: *b}
	if options.Strategy == "section" {
		info.MaxChars = options.MaxChars
	}
	if !*lexicalOnly {
		info.Model, info.Dimensions = cfg.Embedding.Model, cfg.Embedding.Dimensions
	}
	if err := client.CreateIndex(ctx, index, info); err != nil {
		return fmt.Errorf("create staging index %s: %w", index, err)
	}
	vectors := embedding.New(cfg.Embedding)
	batchSize := cfg.Import.BatchSize
	if options.Strategy == "document" && !*lexicalOnly {
		// A single article can take over a minute on a local CPU.
		batchSize = cfg.Import.DocumentBatchSize
	}
	for offset := 0; offset < len(chunks); offset += batchSize {
		batch := chunks[offset:min(offset+batchSize, len(chunks))]
		if !*lexicalOnly {
			input := make([]string, len(batch))
			for i, chunk := range batch {
				input[i] = chunk.EmbeddingText()
			}
			vecs, err := vectors.Embed(ctx, input)
			if err != nil {
				return fmt.Errorf("index %s not published; embed batch starting at %s: %w", index, batch[0].ID, err)
			}
			for i, vector := range vecs {
				batch[i].Embedding = vector
			}
		}
		if err := client.Bulk(ctx, index, batch); err != nil {
			return fmt.Errorf("index %s not published: %w", index, err)
		}
		log.Printf("indexed %d/%d chunks", offset+len(batch), len(chunks))
	}
	if err := client.Publish(ctx, index, alias); err != nil {
		return fmt.Errorf("publish %s to %s: %w", index, alias, err)
	}
	log.Printf("published %s → %s", alias, index)
	return nil
}

func printChunks(dst io.Writer, chunks []corpus.Chunk) error {
	encoder := json.NewEncoder(dst)
	encoder.SetEscapeHTML(false)
	for _, chunk := range chunks {
		if err := encoder.Encode(chunk); err != nil {
			return err
		}
	}
	return nil
}
