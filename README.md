# Distributed Systems Algorithms in Go

Educational Go implementations of distributed snapshot algorithms and a
parallel minimum-spanning-tree simulation. These programs model independent
processes with goroutines and buffered channels, making message flow and
algorithm state visible in the console.

## Implementations

| Implementation | Main idea | Go concepts |
| --- | --- | --- |
| [Chandy-Lamport snapshot](./chandy-lamport/) | Captures a consistent global state over FIFO channels using marker messages | Goroutines, channels, mutexes |
| [Lai-Yang snapshot](./lai-yang/) | Uses message colors to capture a snapshot without requiring FIFO channels | Goroutines, channels, state machines |
| [Parallel MST simulation](./distributed-mst/) | Computes local minimum spanning forests and merges them into a final MST | Goroutines, fan-out/fan-in, Kruskal, union-find |

> [!NOTE]
> The MST implementation is a coordinator/worker simulation based on parallel
> Kruskal processing. It is not an implementation of the Gallager-Humblet-Spira
> distributed MST algorithm.

## Requirements

- Go 1.22 or newer

## Run

```bash
go run ./chandy-lamport
go run ./lai-yang
go run ./distributed-mst
```

## Verify

```bash
go fmt ./...
go test ./...
go vet ./...
```

The simulations are intentionally small and in-memory. They demonstrate the
algorithms and their assumptions; they are not production distributed systems
or network protocols.
