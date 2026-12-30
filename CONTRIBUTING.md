# Contributing

Thanks for helping. Wording and layout fixes are good first changes.

## What you need

- Go, at the version in [`go.mod`](go.mod) or newer

## Where things are

- `data.go` reads the checker's file and refuses one with gaps.
- `page.go` puts it together with the registry and writes the pages.
- `look.go` says which vaults the maintainer should look at after a run.
- `history.go` keeps one reading a day for each vault. The only copy is the published `history.json`.
- `templates/` and `static/` hold the pages and their look.

A wrong number belongs in the [checker](https://github.com/countheld/checker). A wrong fact about a vault, or a new
vault, belongs in the [registry](https://github.com/countheld/registry).

## Sending a change

- Run `gofmt -l .`, `go vet ./...` and `go test ./...` first.
- Look at the page at phone width and in dark mode too.
- Keep a pull request to one thing.
- Update [ROADMAP.md](ROADMAP.md) in the same pull request. If your change touches no item, put
  `Roadmap: none - <reason>` on a line of its own in a commit message. CI checks this.
- A bug fix comes with a test that fails without the fix.

## Things we're strict about

- **Plain words.** Somebody who has never used Stellar should understand the page.
- **Facts only.** Say "not shown". We do not accuse anyone, and we give no scores.
- **The same for every vault.** No vault gets its own layout, colour or place in the list.
- **No scripts and nothing from other sites.**

## Security problems

See [SECURITY.md](SECURITY.md).
