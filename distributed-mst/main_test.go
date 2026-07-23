package main

import "testing"

func TestKruskalProducesExpectedMST(t *testing.T) {
	edges := []Edge{
		{0, 1, 10}, {0, 2, 6}, {0, 3, 5}, {1, 3, 15}, {2, 3, 4},
	}

	mst, total := kruskal(4, edges)

	if len(mst) != 3 {
		t.Fatalf("expected 3 edges, got %d: %v", len(mst), mst)
	}
	if total != 19 {
		t.Fatalf("expected total weight 19, got %d", total)
	}
}

func TestDistributedMatchesSequentialKruskal(t *testing.T) {
	edges := []Edge{
		{0, 1, 4}, {0, 2, 4}, {1, 2, 2}, {1, 3, 5},
		{2, 3, 5}, {2, 4, 6}, {3, 4, 4}, {3, 5, 2},
		{4, 5, 6}, {4, 6, 1}, {5, 6, 3}, {5, 7, 7},
		{6, 7, 2},
	}

	_, sequentialWeight := kruskal(8, edges)
	mst, distributedWeight := distributedMST(8, edges, 4)

	if len(mst) != 7 {
		t.Fatalf("expected 7 edges, got %d", len(mst))
	}
	if distributedWeight != sequentialWeight {
		t.Fatalf("distributed weight %d differs from sequential weight %d",
			distributedWeight, sequentialWeight)
	}
}

func TestDisconnectedGraphReturnsForest(t *testing.T) {
	mst, total := kruskal(4, []Edge{{0, 1, 2}, {2, 3, 3}})
	if len(mst) != 2 || total != 5 {
		t.Fatalf("expected two-edge forest of weight 5, got %v weight %d", mst, total)
	}
}
