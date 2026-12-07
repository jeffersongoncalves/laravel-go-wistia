![Laravel Go Wistia](banners/laravel-go-wistia.png)

# Laravel Go Wistia

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-wistia?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-wistia/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-wistia/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-wistia/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-wistia?style=flat-square)](LICENSE.md)

[Wistia Data API v1](https://docs.wistia.com/docs/data-api) client for [Laravel for Go](https://go.laravel.com): account, projects, medias, stats, visitors, events and captions.

Go port of [jeffersongoncalves/laravel-wistia](https://github.com/jeffersongoncalves/laravel-wistia).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-wistia
```

```go
import wistia "github.com/jeffersongoncalves/laravel-go-wistia"

laravel.Options{
	Packages: []laravel.Package{wistia.New()},
}
```

| Env | Default | |
|---|---|---|
| `WISTIA_API_KEY` | | API token, sent as the basic-auth user |
| `WISTIA_TIMEOUT` | `8` | Seconds |

## Usage

```go
w := wistia.From(ctx)

w.Account(ctx)

projects, err := w.Projects(ctx, url.Values{"page": {"1"}, "per_page": {"50"}})
public := false
w.CreateProject(ctx, "Demos", &public, "Product demos") // nil / "" are not sent
w.UpdateProject(ctx, "p1", map[string]any{"name": "Demos 2026"})
w.DeleteProject(ctx, "p1")

medias, err := w.Medias(ctx, url.Values{"project_id": {"p1"}})
w.Media(ctx, "m1")
w.UpdateMedia(ctx, "m1", map[string]any{"name": "Intro"})
w.CopyMedia(ctx, "m1", "p2") // "" = same project
w.DeleteMedia(ctx, "m1")

w.AccountStats(ctx)
w.ProjectStats(ctx, "p1")
w.MediaStats(ctx, "m1")
w.MediaStatsByDate(ctx, "m1", "2026-12-01", "") // YYYY-MM-DD, "" = open
w.MediaEngagement(ctx, "m1")
w.Visitors(ctx, nil)
w.Visitor(ctx, "visitor-key")
w.Events(ctx, url.Values{"media_id": {"m1"}})

w.Captions(ctx, "m1")
w.CreateCaption(ctx, "m1", "eng", srt) // ISO 639-2 language, SRT contents
```

Single resources are `map[string]any`, lists are `[]map[string]any`. Errors come back as `error`: `*APIError` with Wistia's error (else the raw body), status and body, or the HTTP error. `wistia.WithConfig(cfg)` builds a client without the env.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
