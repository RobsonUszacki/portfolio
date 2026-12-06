# Robson Uszacki — Portfolio

Bilingual developer portfolio. The project gallery features a Go and React tool for generating hex-based biome maps and an Angular and Go character-sheet application.

[View the public preview](https://portfolio-preview.public-preview-18c1a387e96244b19dc688e5d46d4b53.workers.dev/)

## Build locally

Install Go 1.23.2 or a compatible newer release and run:

```sh
go run .
```

The build writes static HTML and assets to `dist/`. Open `dist/index.html` directly or serve the directory with a local static server. The Portuguese site is at `/` and the English site is at `/en/`.

## Source

- `content.go` holds the Portuguese and English content.
- `site/` contains Go HTML templates and the 404 page.
- `static/` contains styles and images.
- `wrangler.jsonc` configures Cloudflare Workers Static Assets to serve `dist/`.
