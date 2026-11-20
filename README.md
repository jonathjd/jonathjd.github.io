# Personal Site Generator

A minimal static site generator for a personal website: articles, news, and a CV. Built in Go, renders Markdown to clean HTML, with a few retro-arcade touches.

## Structure

```
├── config.yaml           # Site configuration
├── content/
│   ├── articles/         # Markdown writings with YAML frontmatter
│   ├── news.yaml         # News feed entries
│   └── cv.yaml           # CV data
├── templates/            # HTML templates (partials.html holds shared fragments)
├── static/               # CSS, JS, images, etc. (copied as-is)
├── cmd/build/            # The generator
└── output/               # Generated site (git-ignored, built by CI)
```

## Usage

```bash
# Download dependencies
make install

# Build the site
make build

# Build and serve locally at http://localhost:8080
make serve

# Clean output
make clean
```

## Writings

Create a markdown file in `content/articles/` with YAML frontmatter:

```markdown
---
title: "Your Article Title"
date: "2024-01-15"
description: "A brief description for listings and RSS."
tags: ["research", "ml"]
category: "technical"   # or "personal"; defaults to "technical"
draft: false
---

Your content here. Supports **Markdown** formatting.
```

Set `draft: true` to exclude from build. The filename (minus `.md`) becomes the URL slug, e.g. `/articles/your-file-name.html`.

Writings are split into two categories, each with its own nav tab and page:

| Category    | Page                   | Nav tab              |
|-------------|------------------------|----------------------|
| `technical` | `/writings/technical/` | Technical Writings   |
| `personal`  | `/writings/personal/`  | Personal Writings    |

`/writings/` shows both, and the home page's "Recent Writings" mixes them with a small category label. An unknown `category` value fails the build. Categories are defined in `categoryDefs` in `cmd/build/main.go`. Individual pieces keep their `/articles/<slug>.html` URLs, and the old `/articles/` list redirects to `/writings/`.

## News Feed

Edit `content/news.yaml`:

```yaml
- date: "2024-01-15"
  content: "Paper accepted to **ICML 2024**!"

- date: "2024-01-01"
  content: "Happy new year."
```

Supports inline Markdown.

## CV

Edit `content/cv.yaml` with your information:

```yaml
name: "Your Name"
title: "Your Title"
email: "you@example.com"
github: "yourusername"
linkedin: "yourusername"
headshot: "/media/headshot.jpg"  # Place image in static/media/headshot.jpg
# ... see cv.yaml for full structure
```

**Headshot:** Place your photo anywhere under `static/` and point `headshot` at its path relative to `static/` (e.g. `static/media/linkedin.jpeg` → `/media/linkedin.jpeg`). Recommended: square image, at least 200x200px. It's displayed cropped to a pixel circle.

## XP (article likes)

Each article ends with an arcade-style **▲ +1 XP** button and a score. Article lists show a small `★ N XP` badge next to articles that have any XP.

- Counts are stored in [Abacus](https://abacus.jasoncameron.dev), a free public counter API, so the site stays fully static. No account or key is needed.
- Each visitor can give an article up to 5 XP. This is tracked in the browser's `localStorage`, so it's a nudge, not a guarantee.
- When served from `localhost`, counts go to a separate `<namespace>-dev` namespace so local testing doesn't affect real scores.
- The widget and badges are hidden until a count loads. Without JavaScript, or if the counter service is down, the site looks exactly as it would without XP.
- Abacus rate-limits to roughly 30 requests per 10 seconds per visitor. Each listed article costs one request, so very long lists may leave some badges hidden.

**Configuration** (optional, in `config.yaml`):

```yaml
xp_namespace: "my-site"   # defaults to "jonathjd-github-io"
# xp_namespace: "off"     # disables XP entirely (no script, no widget)
```

**Swapping the service:** everything lives in `static/xp.js`. Change `API` and the `request()` function to point at another counter service, or a worker of your own.

## Customization

- Edit `static/style.css` for styling (palette and fonts are CSS variables at the top)
- Modify templates in `templates/`
- Add new template types by extending `cmd/build/main.go`

## Deployment

### GitHub Pages (CI/CD)

This repo includes a GitHub Actions workflow that automatically builds and deploys on push to `main`.

**Setup:**

1. Push this repo to `jonathjd.github.io` (or your `username.github.io`)
2. Go to repo Settings → Pages
3. Under "Build and deployment", select **GitHub Actions** as the source
4. Push to `main` - the site will deploy automatically

### Netlify/Vercel

Set build command to `make build` and publish directory to `output`.

### Manual

Run `make build` and copy the `output/` contents to your web server.

## Features

- Markdown with GitHub Flavored Markdown extensions
- Automatic RSS feed generation (`/feed.xml`), styled in the browser via `feed.xsl`
- Collapsible table of contents on articles with 3+ headings
- Technical and Personal writings, each with its own tab and page
- Tag pages (`/tags/<tag>.html`) and a tag index (`/tags/`), generated from article frontmatter
- Estimated reading time in the article header
- Arcade-style XP for articles
- Segmented retro reading-progress bar on article pages
- Dark mode support (follows system preference), with faint CRT scanlines
- Respects `prefers-reduced-motion`
- Responsive design
- JavaScript optional (only used for XP and the reading-progress bar)
- Content-hashed CSS/JS URLs for cache busting
- ~750 lines of Go, ~1000 lines of CSS, ~200 lines of JS

## Dependencies

- Go 1.21+
- [goldmark](https://github.com/yuin/goldmark) - Markdown parser
- [yaml.v3](https://gopkg.in/yaml.v3) - YAML parser
- Fonts (Google Fonts): Literata, IBM Plex Sans, Silkscreen
