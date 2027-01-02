<p align="center"><img src="https://raw.githubusercontent.com/countheld/.github/main/profile/logo.svg" alt="Countheld logo: a one-eyed tape measure" width="120"></p>

# Countheld site: Stellar vault totals anyone can check

[![Built for Stellar](https://img.shields.io/badge/built%20for-Stellar-000000?logo=stellar&logoColor=white)](https://stellar.org)
[![Soroban](https://img.shields.io/badge/reads-Soroban%20vaults-7B61FF)](https://developers.stellar.org/docs/build/smart-contracts/overview)
[![CI](https://github.com/countheld/site/actions/workflows/ci.yml/badge.svg)](https://github.com/countheld/site/actions/workflows/ci.yml)
[![Daily run](https://github.com/countheld/site/actions/workflows/publish.yml/badge.svg)](https://github.com/countheld/site/actions/workflows/publish.yml)
![Network](https://img.shields.io/badge/network-Stellar%20mainnet%2C%20read%20only-blue)
![Status](https://img.shields.io/badge/status-early%2C%20not%20audited-orange)
[![Licence](https://img.shields.io/badge/licence-MIT-lightgrey)](LICENSE)

**Built for Stellar.** **[See the live page](https://countheld.github.io/site/)** · **[How to read a vault page](https://countheld.github.io/site/guide/)** · **Documentation:** [Why this exists](#why-this-exists) · [How fresh it is](#how-fresh-it-is) · [See it on your computer](#see-it-on-your-computer) · [How the page stays fair](#how-the-page-stays-fair) · [Limits](#what-the-page-cannot-tell-you) · [How it works](ARCHITECTURE.md) · [Roadmap](ROADMAP.md) · [Contribute](CONTRIBUTING.md) · [Security](SECURITY.md)

The web page that shows what each Stellar vault says it has, how much of that anyone can see, and who can stop, move or
change it.

## Why this exists

The checker can already answer how much of a vault's total can be seen, but only for someone who can run a program.
The person deciding whether to put money in a vault should not have to. This repository turns the answers into pages
that need no account, no wallet and no scripts, keeps each day's reading, and publishes the same figures as a file for
other programs.

## The three parts

| Repository | What it does |
|---|---|
| [registry](https://github.com/countheld/registry) | says which vaults to read, and where each one's total comes from |
| [checker](https://github.com/countheld/checker) | reads each vault on Stellar and works out what can be seen |
| **site** (this one) | turns those answers into the [web page](https://countheld.github.io/site/), once a day |

## Who it is for

- **People about to put money in a Stellar vault.** They look the vault up. They need no account and no wallet.
- **Wallets and apps that offer vaults to their users**, who have to check them first.
- **Sites and researchers that publish vault totals.** The same numbers are in `data.json` next to the pages, and every
  day's totals are in `history.json`.

## See it on your computer

You need [Go](https://go.dev/dl/).

```sh
go tool checker -json -out latest.json   # reads every vault, takes a few minutes
go run .                              # writes the site to public/
```

Then open `public/index.html`.

## How fresh it is

The page is a record of the last time it was read, not a live view. It is read again every day: the run is set for
05:17 UTC, and GitHub may start it hours late. It is also read again when this repository changes.

- **The front page and each vault's page say at the top when they were read.** Check that date first: after two days,
  treat the numbers as out of date. The pages have no scripts, so they cannot work out their own age.
- **The daily run badge** above opens the list of runs, with whether each one succeeded. A failed run does not always
  mean the page is old: the last check runs after publishing, and fails the run so that someone looks.
- **GitHub switches a daily run off** after 60 days with no activity in the repository, and tells the maintainer by
  email. Until it is switched on again on the Actions tab, the page keeps its old date.

## How the page stays fair

- Vaults are in order of name, and every vault gets the same layout. There are no scores and no warning colours.
- "Not shown" is explained wherever it appears: it does not mean the money is gone.
- Where the vault's operator can set part of the total, its page says how much, and when they last did.
- Each vault's page says who can stop withdrawals, send the money out, set the total, change the fee or replace the
  code, and how many signatures it takes. A power nobody holds is listed too. Having a power is not shown as a fault.
- Money a linked wallet has borrowed is taken off. Other tokens it has borrowed are listed and are not in the
  percentage.
- Other tokens a linked wallet holds are not in the percentage either. Where a price is published on Stellar, it is
  shown beside them with its day, as someone else's figure for what they are worth.
- A vault that says it holds nothing gets no percentage.
- A vault that could not be read says so. It never shows a zero instead.
- Money a vault says is in a strategy this check cannot read is part of "not shown", and its page says that it was never
  looked for.
- A vault that no longer runs the code we wrote about says so on both pages.
- When either of those happens, the daily run is marked failed after publishing, so someone looks. So it is when a
  token the list does not name arrives in a linked wallet, or when who can change a vault is not what the last reading
  said. A vault that could not be read for some days is still compared with the last time it was.
- 99.99% is written as 99.9%, never as 100%.
- If no vault could be read, the old page stays up with its old date.
- Each vault's page lists the last 30 days it was read. A day when it could not be read is left out, not filled in.
  History starts on 30 December 2026: a day is not worked out after the fact.
- The pages have no scripts and load nothing from other sites, so nobody is tracked.

## What the page cannot tell you

- **What is true now.** Numbers can change a minute after they are read. Each page shows when that was.
- **Anything the checker cannot see.** Its [limits](https://github.com/countheld/checker#what-it-cannot-see) are this
  page's limits.
- **Whether a vault is safe.** It shows where money can be seen, not what may happen to it.
- **What happened before 30 December 2026**, or on a day when a vault could not be read.

The only copy of the past days is the `history.json` that is published with the pages. Keep your own if you rely on it.

## Licence

[MIT](LICENSE)
