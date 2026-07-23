# Parallel Minimum Spanning Tree Simulation

This coordinator/worker simulation partitions an undirected weighted graph,
computes a minimum spanning forest for each partition, merges the candidate
edges, and runs Kruskal's algorithm over the merged set.

The local forests can safely discard cycle edges from their partitions: an edge
discarded as the heaviest edge of a local cycle cannot be required by a global
minimum spanning tree. The final coordinator still performs the global
cycle/weight selection.

## Run

```bash
go run ./distributed-mst
go test ./distributed-mst
```

## Complexity

- Kruskal sorting: `O(E log E)`
- Union-find operations: almost constant amortized time
- Worker phases execute concurrently in this in-memory simulation

## Clarification

This is not a fully decentralized MST protocol and does not implement GHS.
Workers are goroutines, and a central coordinator merges their results.
