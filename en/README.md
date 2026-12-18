# The Go Programming Language Specification (golang-spec)

This repository hosts the Korean translation and synchronized English reference of [The Go Programming Language Specification](https://go.dev/ref/spec) (**Language version go1.27**), maintained by **GDG Golang Korea**.

- **Live Web Viewer**: [golangkorea.github.io/golang-spec](https://golangkorea.github.io/golang-spec/)
- **Repository**: [github.com/golangkorea/golang-spec](https://github.com/golangkorea/golang-spec)
- **Official Source**: [go.dev/ref/spec](https://go.dev/ref/spec)

## Structure

- `en/`: Synchronized directly from `https://go.dev/ref/spec` via `scripts/sync_en_spec.py` (19 chapters, 127 sections).
- `ko/`: Complete Korean translation and glossary (`ko/GLOSSARY.md`) aligned 1-to-1 with `en/`.
- `internal/specweb/`: Zero-dependency Go static site generator powering the GitHub Pages viewer.

## Contributing

To suggest fixes, report typos, or propose terminology updates, please open an [issue](https://github.com/golangkorea/golang-spec/issues) or submit a pull request on GitHub, and verify locally with:

```sh
python3 scripts/verify_spec.py
go test -race -v ./...
```
