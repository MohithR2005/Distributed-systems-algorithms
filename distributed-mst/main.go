package main

import (
	"fmt"
	"sort"
	"sync"
)

type Edge struct {
	U, V   int
	Weight int
}

type DSU struct {
	parent []int
	rank   []int
}

func NewDSU(n int) *DSU {
	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	return &DSU{parent: parent, rank: make([]int, n)}
}

func (d *DSU) Find(x int) int {
	if d.parent[x] != x {
		d.parent[x] = d.Find(d.parent[x])
	}
	return d.parent[x]
}

func (d *DSU) Union(x, y int) bool {
	rx, ry := d.Find(x), d.Find(y)
	if rx == ry {
		return false
	}
	if d.rank[rx] < d.rank[ry] {
		d.parent[rx] = ry
	} else if d.rank[rx] > d.rank[ry] {
		d.parent[ry] = rx
	} else {
		d.parent[ry] = rx
		d.rank[rx]++
	}
	return true
}

func kruskal(n int, edges []Edge) ([]Edge, int) {
	sorted := append([]Edge(nil), edges...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Weight != sorted[j].Weight {
			return sorted[i].Weight < sorted[j].Weight
		}
		if sorted[i].U != sorted[j].U {
			return sorted[i].U < sorted[j].U
		}
		return sorted[i].V < sorted[j].V
	})

	dsu := NewDSU(n)
	mst := make([]Edge, 0, n-1)
	total := 0
	for _, edge := range sorted {
		if dsu.Union(edge.U, edge.V) {
			mst = append(mst, edge)
			total += edge.Weight
		}
	}
	return mst, total
}

func distributedMST(n int, edges []Edge, workers int) ([]Edge, int) {
	if workers < 1 {
		workers = 1
	}
	partitions := make([][]Edge, workers)
	for i, edge := range edges {
		partitions[i%workers] = append(partitions[i%workers], edge)
	}

	out := make(chan []Edge, workers)
	var wg sync.WaitGroup
	for id, partition := range partitions {
		wg.Add(1)
		go func(id int, partition []Edge) {
			defer wg.Done()
			localForest, _ := kruskal(n, partition)
			fmt.Printf("worker %d: %d edges -> %d candidates\n",
				id, len(partition), len(localForest))
			out <- localForest
		}(id, partition)
	}
	wg.Wait()
	close(out)

	var candidates []Edge
	for localForest := range out {
		candidates = append(candidates, localForest...)
	}
	return kruskal(n, candidates)
}

func main() {
	const vertices = 8
	edges := []Edge{
		{0, 1, 4}, {0, 2, 4}, {1, 2, 2}, {1, 3, 5},
		{2, 3, 5}, {2, 4, 6}, {3, 4, 4}, {3, 5, 2},
		{4, 5, 6}, {4, 6, 1}, {5, 6, 3}, {5, 7, 7},
		{6, 7, 2},
	}

	mst, total := distributedMST(vertices, edges, 4)
	fmt.Printf("\nMST (%d edges), total weight %d\n", len(mst), total)
	for _, edge := range mst {
		fmt.Printf("%d -- %d : %d\n", edge.U, edge.V, edge.Weight)
	}
}
