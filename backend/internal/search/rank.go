package search

import (
	"sort"

	"natsusaka-search/internal/es"
)

type Contribution struct {
	Rank  int     `json:"rank"`
	Score float64 `json:"score"`
	RRF   float64 `json:"rrf"`
}

type Fused struct {
	Result  Result        `json:"result"`
	Lexical *Contribution `json:"lexical,omitempty"`
	Vector  *Contribution `json:"vector,omitempty"`
	Score   float64       `json:"rrf_score"`
}

// Fuse scores each chunk once per input list. Absent chunks contribute zero.
func Fuse(lexical, vector []es.Hit, constant int) []Fused {
	byID := make(map[string]*Fused, len(lexical)+len(vector))
	for i, hit := range lexical {
		if _, exists := byID[hit.ID]; exists {
			continue
		}
		part := contribution(i+1, constant, hit.Score)
		byID[hit.ID] = &Fused{Result: result(hit), Lexical: part, Score: part.RRF}
	}
	for i, hit := range vector {
		if _, exists := byID[hit.ID]; !exists {
			byID[hit.ID] = &Fused{Result: result(hit)}
		}
		row := byID[hit.ID]
		if row.Vector == nil {
			row.Vector = contribution(i+1, constant, hit.Score)
			row.Score += row.Vector.RRF
		}
	}
	order := make([]Fused, 0, len(byID))
	for _, row := range byID {
		order = append(order, *row)
	}
	sort.Slice(order, func(i, j int) bool {
		if order[i].Score == order[j].Score {
			return order[i].Result.ChunkID < order[j].Result.ChunkID
		}
		return order[i].Score > order[j].Score
	})
	return order
}

func contribution(rank, constant int, score float64) *Contribution {
	return &Contribution{Rank: rank, Score: score, RRF: 1 / float64(constant+rank)}
}
