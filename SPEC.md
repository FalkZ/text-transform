This is the official specification of this repo. It MUST NOT be modified by Agents.

All information in this document is considered MUST. MAY & SHOULD are left to the Agent.

# tt — Text Transform CLI

CLI that converts between text formats with sane defaults, no flags needed.

```bash
tt [in_path] [out_path]
tt test.html test.epub
```

Pipeline: `main.go` reads → transforms → writes.

## Conversion Pipeline

All inputs convert to **markdown first**, then markdown renders to the target format.

```
pdf     html    md   txt
 │       │      │    │
 └───────┼──────┘────┘
         │
         v
        md
        │
  ┌─────┼─────┬────┐
  v     v     v    v
epub   html   md  txt
        |
        v
       pdf
```

**Supported inputs:** pdf, html, md, txt.

**Supported outputs:** epub, html, pdf, md, txt (same as md).

## HTTP Fetching

When `in_path` starts with `http://` or `https://`, tt fetches via HTTP GET. File type determined from the response body's mimetype. Falls back to HTML if none detected. Errors on error status codes. Follows redirects.

---

# Interfaces

Defined in `./interfaces.go` and `transforms/interfaces.go`. NEVER modify these files unless explicitly instructed.

---

# Parsing

NEVER use regex for parsing. Use Goldmark or an HTML parser. If insufficient, write a recursive descent parser.

---

# Components

## Read File `./read_file.go`

Implements `FileReader`.

## Write File `./write_file.go`

Implements `FileWriter`.

## Progress `./progress.go`

Live-updating progress % in the console.

## Transforms `./transforms/*.go`

One file per direction, e.g. `in_pdf.go`, `out_html.go`. Functions implement `FileTransformer`, named e.g. `TransformPdfToMd`.

Every transformer checks at the first lines:

- Correct file extension
- Expected content type (PDF: BinaryContent, others: TextContent)

---

# Images

Image references are preserved as **file paths** throughout the pipeline — NEVER inline as base64 data URIs.

## Name Normalization

Keep source image names when possible. On duplicates, append index.

Rules:

- Alphanumeric only
- ä → ae
- spaces, \_, - → -
- Lowercase
- Falls back to "image" when empty after normalization

## Images in md/txt/html Output

When markdown contains images, output becomes a directory:

```
tt page.html out.md
```

Without images → `out.md`
With images → `out/out.md` + `out/image1.png` + `out/image2.jpg` + ...

## Images in epub Output

Images embedded directly into the epub container as packaged files.

---

# HTML Output

Syntax-highlighted, styled like GitHub's markdown preview.
Layout: `max-width:980px;margin:0 auto;padding:32px`.

---

# Heading Handling

Headings (h1–h3) signal new sections. In epub, each heading creates a new chapter. Content before the first heading becomes an "Intro" chapter.

---

# Heuristics

No heuristics or assumptions in the code unless specified here.

## HTML Content Extraction

Uses `go-readability` to extract relevant content.

## HTML Code Block Language Detection

Language detected from HTML attributes in priority order:

1. CSS class `language-*` or `lang-*`
2. Data attributes `data-language` or `data-lang`

If a `class` with a language prefix exists, data attributes are NOT promoted.

## PDF Extraction

All PDF extraction heuristics defined in `transforms/pdf_heuristics.go`.

**Title deduplication:** When PDF metadata contains a title, body H1 headings matching that title are removed and replaced with a single canonical H1 from the metadata.

**Inline labels:** When a heading-classified line's text matches `^#\d+` (e.g. `#3`, `#47`), it is a styled inline label, not a structural heading. The `#` is escaped (`\#`) and the line is emitted as body text.

---

# Debug Flag `--debug`

Verifies epub output using https://github.com/bitfield/checkepub.
