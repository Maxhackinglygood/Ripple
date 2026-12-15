# RIPPLE baseline

RIPPLE explores the consequences of vehicle relocation in a synthetic transport network.

## Run
Requires Go 1.20 or newer. No third-party dependencies.
```sh
GOPROXY=off GOSUMDB=off go test -count=1 ./...
go run .
```

## Current scope
Single-interval relocation comparisons, multi-interval passenger backlog, directed road connectivity and shortest travel times.

## Known limitations
Vehicles become available again each interval; travel times are not yet integrated with service scheduling. Integer arithmetic is not comprehensively overflow-checked. The CLI demonstrates only the single-interval model. Data is fictional.

## Development direction
Integrate routing and service timing, validate conservation invariants, and develop meaningful scenario comparisons. These are possible directions, not completed features.
