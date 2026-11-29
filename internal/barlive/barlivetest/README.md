# barlivetest

## Overview

Package `barlivetest` provides stand-ins for the BAR Live Services (Teiserver, bar-db, the replay storage) in tests of
`barlive` and of code that uses a `barlive.Client`, much as `net/http/httptest` does for HTTP servers. It is a helper
package that is not itself a test, and it is imported by `internal/barlive` tests and
`internal/replay/downloader/downloader_test.go`.

- `Server` is a local HTTP server that records every request. A test registers the handlers it needs, so it can send
  exact responses: real ones from files, errors, broken downloads.
- `Fake` is a `Server` that plays all three services from the data in its fields. It is for tests that care about
  what the services hold, not about their exact responses.

## Interface

- `Server`, which embeds `*http.ServeMux`: `NewServer()`, `Close()`, `Client(options ...barlive.Option)
  *barlive.Client`, `Requests() []Request`, `RequestsTo(path string) []Request` [server.go:Server]
- `Request` (`Path`, which is escaped, plus `Query` and `Header`) [server.go:Request]
- `StoragePath = "/storage"`, the path of the replay storage on a `Server` [server.go:StoragePath]
- Handlers: `ServeString(status, contentType, body)`, `ServeJSON(status, value)`, `ServeJSONFile(status, filePath)`,
  `ServeDemo(content)` [server.go]
- `Fake` with fields `Season`, `GameTypes`, `Leaderboards`, `Replays`, `FileNames`, `Demos`; `NewFake()`,
  `AddReplay(id, fileName, allyTeamSizes, players...) error`, `StorageRequests() int` [fake.go:Fake]
- `Fake` routes: `GET /teiserver/api/public/leaderboard`, `GET /teiserver/api/public/leaderboard/{season}`,
  `GET /replays`, `GET /replays/{id}`, `GET /storage/demos/{fileName}` [fake.go:NewFake]
- Test data: `DemoFile(gameID string) ([]byte, error)`, a gzip demo with a valid header (engine `2026.07.04`) followed
  by filler; `ReplaySummary(id string, allyTeamSizes ...int) barlive.ReplaySummary` [data.go]

## Invariants

- A client from `Server.Client` fails every request to a host other than the server (`localTransport`), so no test
  can reach the real services. The server's transport and URLs are appended after the caller's options, so those
  options cannot redirect the client [server.go:Client, localTransport.RoundTrip].
- `Server.Client` turns off the rate limit (`WithMaxRequestRate(0)`) unless the caller's options set one
  [server.go:Client].
- A `Server` answers 404 to any request without a registered handler [server.go:Server].
- `Fake`: set its fields before the client's first request, and don't change them while it runs. Its replay search
  looks only at the first `players` value, `page` (default 1) and `limit` (default 24), and returns
  `TotalResults: -1`. An unknown replay ID gets bar-db's JSON 404. An unknown season, page or limit gets 400
  [fake.go:Fake, serveReplays, serveReplay, serveLeaderboards].
- `DemoFile` needs a hex game ID of exactly the header's `GameID` length [data.go:DemoFile].
- `ServeDemo` answers with content type `application/x-www-form-urlencoded`, as the real storage does
  [server.go:ServeDemo].

## Side Effects

- `NewServer` and `NewFake` start an `httptest.Server` on a local port. Callers must `Close()` it [server.go:NewServer].
- The request log is guarded by a mutex, so recording and `Requests` are safe while handlers run concurrently
  [server.go:Server].
- `ServeJSONFile` reads the given file each time it serves a request [server.go:ServeJSONFile].

## Verification

- Run: `go test ./internal/barlive/...` (the package has no tests of its own; `barlive`'s tests exercise it)
