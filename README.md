# Countheld site

The web page that shows what each Stellar vault says it has, and how much of that anyone can see.

The numbers come from the [checker](https://github.com/countheld/checker). The list of vaults comes from the
[registry](https://github.com/countheld/registry). This repository only turns them into pages.

## Who it is for

- **People about to put money in a Stellar vault.** They look the vault up. They need no account and no wallet.
- **Wallets and apps that offer vaults to their users**, who have to check them first.
- **Sites and researchers that publish vault totals.** The same numbers are in `data.json` next to the pages.

## See it on your computer

You need [Go](https://go.dev/dl/).

```sh
go tool checker -json > latest.json   # reads every vault, takes about a minute
go run .                              # writes the site to public/
```

Then open `public/index.html`.

## How the page stays fair

- Vaults are in order of name, and every vault gets the same layout. There are no scores and no warning colours.
- "Not shown" is explained wherever it appears: it does not mean the money is gone.
- A vault that could not be read says so. It never shows a zero instead.
- 99.99% is written as 99.9%, never as 100%.
- If no vault could be read, the old page stays up with its old date.
- The pages have no scripts and load nothing from other sites, so nobody is tracked.

## Licence

[MIT](LICENSE)
