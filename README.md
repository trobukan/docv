# docv

[![CI](https://github.com/trobukan/docv/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/trobukan/docv/actions/workflows/ci.yml)
[![Latest release including previews](https://img.shields.io/github/v/release/trobukan/docv?include_prereleases&style=flat-square&color=7985D2)](https://github.com/trobukan/docv/releases)
[![Go version](https://img.shields.io/github/go-mod/go-version/trobukan/docv?style=flat-square&color=7985D2)](https://github.com/trobukan/docv/blob/main/go.mod)

Read the documentation already installed on your Linux machine. Run `docv` to
search `/usr/share/doc` in your browser, or `docv btop` to jump straight to
the docs for an installed package. The catalog and built-in document readers
work offline.

| Package catalog · dark theme | Markdown reader · light theme |
|---|---|
| [![Package search and favorites](docs/screenshots/catalog.png)](docs/screenshots/catalog.png) | [![The btop README in the Markdown reader](docs/screenshots/reader.png)](docs/screenshots/reader.png) |

## Quick start

Download `checksums.txt` and the archive for your Linux machine from
[Releases](https://github.com/trobukan/docv/releases). Choose `amd64` for
`x86_64` or `arm64` for `aarch64`. See the [changelog](CHANGELOG.md) for
what changed in each version.

In the download directory, verify the archive:

```sh
sha256sum --check --ignore-missing checksums.txt
```

Check that your archive is listed as `OK` before extracting it. For `amd64`:

```sh
tar -xzf docv_linux_amd64.tar.gz
./docv -version
./docv
```

Open the local URL printed in the terminal if your browser doesn't open
automatically. Press `Ctrl+C` to stop the server. The binary requires Linux
with `/usr/share/doc`; automatic browser launch uses `xdg-open` from `xdg-utils`.

## Usage

```sh
./docv                              # Browse all packages
./docv btop                         # Open an installed package
./docv -no-browser -port=0 flatpak   # Print a URL on a free port
```

Use a directory name from `/usr/share/doc` in place of `btop` or `flatpak`.
Available documents vary by distribution. The interface is in Spanish.

| Option | Description | Default |
|---|---|---|
| `-port` | Local HTTP port. Use `0` to let Linux choose a free port. | `8080` |
| `-no-browser` | Print the URL without launching a browser. | `false` |
| `-version` | Print the version and exit. | `false` |

## Reading and navigation

- Press `/` to search by package name and `Enter` to open the first result.
- Star packages to save favorites. Use the sun or moon button to switch themes.
  Your browser stores these preferences and the last 20 packages locally, per port.
- Select **archivos** to browse package files, even when a package has an
  `index.html`. Use **← catálogo** to return to the search and scroll position
  saved in that tab.
- In Markdown, use the table of contents to jump between headings or copy code
  from a block. Tables, relative links and local images are supported.
- Reopen a document to resume reading. Use the star in the Markdown or man
  table of contents to save a section in **marcadores**.
- Open man pages such as `tool.1` or `tool.1.gz` from **archivos** when they
  are available in the package's documentation directory.
- Open supported documents ending in `.gz`, `.bz2` or `.xz` from **archivos**
  without extracting them first. The decompressed size limit is 8 MiB.
- Open `.info` manuals from **archivos** and follow the previous, next and
  parent node links when their targets are in the same manual.

## How it works

The Go binary embeds the web interface and fonts. It starts an HTTP server on
`127.0.0.1` and restricts file access to `/usr/share/doc`. Opening a package
directly further limits the server to that package's directory.

When you open a package, docv looks for a starting document in this order:

1. `index.html` at the package root.
2. `html/index.html`, then `docs/index.html`.
3. `readme.html`.
4. A single `.html` file at the root, if exactly one exists.
5. `README.md`, `README.txt`, then `README`.

If none match, docv shows a directory listing.

## Limitations and security

- Goldmark renders `.md` and `.markdown` files up to 8 MiB. The reader skips
  raw HTML and blocks remote images. Chroma highlights code offline in both
  themes. Blocks over 64 KiB or without a recognized language stay plain text.
- Local HTML runs in a sandboxed frame. It can execute scripts and request
  external resources. Only open HTML from sources you trust.
- The man reader supports common `man` and `mdoc` formatting. It ignores
  roff instructions such as file includes and does not invoke a formatter.
- XZ uses LZMA2 and accepts dictionaries up to 64 MiB.
- The GNU Info reader accepts single-file UTF-8 manuals in the package's
  documentation directory. Menus and inline references are displayed as text;
  split manuals and links to other manuals are not supported.

## Development

To build from source, install Git and Go 1.27.5 or later:

```sh
git clone https://github.com/trobukan/docv.git
cd docv
go build -o docv ./cmd/docv
./docv -no-browser -port=0
```

With Make, `make` builds the binary and `make run` opens the catalog.
Use `make run ARGS="-no-browser btop"` to pass options. Run `make check`
for `go vet`, tests with the race detector and a build. Race detection
requires cgo and a compatible C compiler.

`make install` installs to `~/.local/bin` without `sudo`. Set `PREFIX` to
change the destination or stage a package with `make install PREFIX=/usr DESTDIR="$PWD/pkg"`.
Run `make help` for all targets.

| Directory | Responsibility |
|---|---|
| `cmd/docv` | CLI flags and server startup |
| `internal/docs` | Starting document selection |
| `internal/infodoc` | GNU Info node parsing |
| `internal/manpage` | Man page parsing |
| `internal/markdown` | Markdown rendering and syntax highlighting |
| `internal/web` | HTTP routes, catalog, reader, templates and static assets |

## License

docv is available under the [MIT License](LICENSE). The bundled JetBrains Mono
font is distributed under the [SIL Open Font License](internal/web/static/OFL.txt).
See [third-party notices](THIRD_PARTY_NOTICES.txt) for the Go runtime and libraries.
