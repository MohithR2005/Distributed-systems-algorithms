# Lai-Yang Distributed Snapshot

This simulation demonstrates a color-based snapshot for distributed systems
where communication channels do not need to be FIFO.

## Algorithm

- Processes and messages begin **white**.
- The initiator records its state and becomes **red**.
- A white process that receives a red message records its state before
  processing that message and becomes red.
- White messages that cross the recorded cut are retained as in-transit
  channel state.

The demo uses a three-process ring and explicitly sends red messages so the
snapshot propagates.

## Run

```bash
go run ./lai-yang
go test ./lai-yang
```

## Scope

This is an educational, in-memory simulation. A complete deployed snapshot
service would additionally need snapshot collection, termination detection,
failure handling, and durable storage.
