package store

import (
	"testing"

	"paper-rag-backend/internal/model"
)

func TestRRFMergeUsesAllOriginalRanksBeforeTruncating(t *testing.T) {
	twoRouteLeader := SearchResult{Chunk: model.Chunk{DocumentID: "a"}}
	threeRouteMatch := SearchResult{Chunk: model.Chunk{DocumentID: "b"}}
	vectorOnly := SearchResult{Chunk: model.Chunk{DocumentID: "c"}}
	fulltextOnly := SearchResult{Chunk: model.Chunk{DocumentID: "d"}}
	lexicalLeader := SearchResult{Chunk: model.Chunk{DocumentID: "e"}}

	got := rrfMerge(1,
		[]SearchResult{twoRouteLeader, vectorOnly, threeRouteMatch},
		[]SearchResult{twoRouteLeader, fulltextOnly, threeRouteMatch},
		[]SearchResult{lexicalLeader, threeRouteMatch},
	)
	if len(got) != 1 || got[0].Chunk.DocumentID != threeRouteMatch.Chunk.DocumentID {
		t.Fatalf("RRF result = %+v, want only chunk from document %q", got, threeRouteMatch.Chunk.DocumentID)
	}
	wantScore := float32(1.0/63 + 1.0/63 + 1.0/62)
	if got[0].Score != wantScore {
		t.Errorf("RRF score = %v, want %v", got[0].Score, wantScore)
	}
}
