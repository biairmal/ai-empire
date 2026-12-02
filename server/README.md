# AI Empire server

The API, scheduler and migrations of AI Empire, in one binary:

| Mode | Does |
|---|---|
| `serve` (default) | The HTTP API. Every `/v1` route except `/v1/internal` is an owner route and needs the `empire:manage` permission from a go-identity token |
| `scheduler` | Background jobs: the outbox dispatcher and its cleanup (later: expired leases, GitHub polling, log pruning) |
| `migrate up\|down\|status\|create <name>` | Goose migrations in the `app` schema |

It started from [go-service-template](https://github.com/biairmal/go-service-template) `main` at
[`16094fa`](https://github.com/biairmal/go-service-template/tree/16094fa0d567d8ed140ecb80779be97ff77274f1) and keeps
its conventions ([AGENTS.md](AGENTS.md)). The template's README at that commit is the guide for
[adding a module](https://github.com/biairmal/go-service-template/blob/16094fa0d567d8ed140ecb80779be97ff77274f1/README.md#add-a-module)
and [adding a migration](https://github.com/biairmal/go-service-template/blob/16094fa0d567d8ed140ecb80779be97ff77274f1/README.md);
its `note` module is the worked example ([docs/PATTERNS.md](docs/PATTERNS.md) quotes it).

## Run

The whole stack (Postgres, identity, api, scheduler, web, Caddy) is the repo root's `make up`. To run the API from
source against that stack's Postgres:

```sh
cp .env.example .env    # auth off: every request is a fixed dev admin
make migrate-up
make run                # http://localhost:8080
curl -s localhost:8080/v1/board
```

## Commands

```sh
make check             # CI gate: format-check, lint, unit and architecture tests, coverage, vulncheck
make test-integration  # all tests, Testcontainers needs Docker
make swagger           # regenerate api/swagger (committed; web generates its API types from it)
make help
```

## API

`make swagger` writes `api/swagger/swagger.json`. The web app copies it with `bun run api:sync:empire` in `web/` and
generates its types from it, so after an API change run both and commit the results.
