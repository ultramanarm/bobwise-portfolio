# Bobwise — synthetic recommendation engine

This is a small, isolated portfolio excerpt from Bobwise, a read-only macOS
Battlegrounds companion project. It demonstrates a Go state model and an
explainable, deterministic recommendation engine; it is not the full overlay.
No game access, live logs, client records, network calls, scraping, screenshots,
game input, card art or production code history are part of this excerpt.
All cards and scenario data are fictional. Hearthstone and Battlegrounds are
trademarks belonging to their owners; this project is not affiliated with or
endorsed by them.

## Run

Use Go 1.23+.

```sh
go test ./...
go run ./cmd/demo
```

The command reads only seven embedded synthetic state snapshots and emits JSON
frames. It has no external-file or live-mode argument. Missing or inconsistent
state, unknown costs, unsupported mechanics, mode/phase and build mismatches
trigger conservative advice gates. Alternative purchases use observed snapshot
facts; no combat simulation, strategic accuracy or complete live compatibility
is claimed. Tests cover ordinary purchase/economy and held-out synthetic
legality cases. Live recommendations in the original project remain under
validation; no actual live recommendation result is presented here.

## Project notes

The original project is a portfolio experiment directed by Zhu Zhi Yu, with
AI-assisted development and testing. This excerpt retains the upstream MIT
license and Go third-party notice. It excludes the original repository history,
deployment, local collection, logs, screenshots, third-party card models, and UI.
This portfolio wrapper and documentation were prepared with AI assistance.
