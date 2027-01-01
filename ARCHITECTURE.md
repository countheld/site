# How the site works

For people changing the code. What the pages mean is in the [README](README.md).

## One run

```text
checker -json          reads every vault on Stellar mainnet      -> latest.json
curl history.json      the days published last time              -> previous.json
go run . -history ...  builds the pages and adds today           -> public/
GitHub Pages           puts public/ online
go run . -check        fails the run when someone should look, comparing who can change each vault
                       with the data.json published last time
```

`.github/workflows/publish.yml` does this every day and on every change to `main`. There is no database and no server.
Beside the pages, `public/` holds `history.json` and `data.json`, the checker's file as it was written.
The checker is used at the version written in `go.mod`, and so is the [registry](https://github.com/countheld/registry).

## The parts

| File | What it does |
|---|---|
| `main.go` | the steps, in order |
| `data.go` | reads the checker's file, and refuses one with anything left out |
| `history.go` | keeps each vault's days, and refuses a damaged file |
| `page.go` | joins the registry with the results and writes the pages |
| `powers.go` | who can change each vault, in the page's words |
| `watch.go` | whether who can change a vault differs from the last reading |
| `look.go` | names the vaults a person should look at |
| `templates/`, `static/` | the words and the looks |

## What stops a run

- No vault could be read. The old page stays up.
- An amount, a time or a token is left out of the checker's file.
- The past days cannot be downloaded, or the file is damaged. Nothing is overwritten.

One vault that could not be read does not stop a run. Its page says so, and the run is marked failed after publishing.

## Rules that should not break

- A missing amount is never shown as zero.
- Every vault gets the same layout. No scores, ratings or warning colours.
- The pages have no scripts and load nothing from other sites.
