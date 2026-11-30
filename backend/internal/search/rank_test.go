package search

import (
	"math"
	"testing"

	"natsusaka-search/internal/es"
)

func TestFuseUsesRankAndAddsBothContributions(t *testing.T) {
	lexical := []es.Hit{{ID: "a", Score: 22}, {ID: "b", Score: 1}}
	vector := []es.Hit{{ID: "b", Score: 0.5}, {ID: "c", Score: 0.4}}
	out := Fuse(lexical, vector, 10)
	if len(out) != 3 {
		t.Fatalf("got %d results, want 3", len(out))
	}
	best := out[0]
	if best.Result.ChunkID != "b" || best.Lexical.Rank != 2 || best.Vector.Rank != 1 ||
		math.Abs(best.Score-(1.0/12+1.0/11)) > 1e-12 {
		t.Fatalf("unexpected top result: %+v", best)
	}
	if out[1].Result.ChunkID != "a" || out[1].Vector != nil || out[2].Lexical != nil {
		t.Fatalf("missing branches must contribute zero: %+v", out)
	}
}

func TestFuseBreaksTiesByChunkID(t *testing.T) {
	out := Fuse([]es.Hit{{ID: "z"}}, []es.Hit{{ID: "a"}}, 60)
	if len(out) != 2 || out[0].Result.ChunkID != "a" || out[0].Score != out[1].Score {
		t.Fatalf("expected two tied scores ordered by chunk ID: %+v", out)
	}
}
