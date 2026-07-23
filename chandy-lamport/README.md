# Chandy-Lamport Distributed Snapshot

This simulation captures a consistent global state in a distributed system
whose communication channels are reliable and FIFO.

## Algorithm

1. The initiator records its local state and sends a marker on every outgoing
   channel.
2. A process receiving its first marker records its local state, records the
   marker's incoming channel as empty, begins recording its other incoming
   channels, and forwards markers.
3. A later marker closes recording for that incoming channel.
4. Messages received while a channel is being recorded form that channel's
   in-transit state.

The demo uses a ring: `P1 -> P2 -> P3 -> P1`.

## Run

```bash
go run ./chandy-lamport
go test ./chandy-lamport
```

## Assumptions

- Processes do not fail during the snapshot.
- Channels are reliable, unidirectional, and FIFO.
- The program is an in-memory simulation using buffered Go channels.
