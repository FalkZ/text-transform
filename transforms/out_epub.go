package transforms

import (
	"bytes"
	_ "embed"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-shiori/go-epub"
	xhtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

//go:embed assets/highlight.css
var highlightCSS string

type chapter struct {
	title string
	body  string
}

func headingTitle(line string) (string, bool) {
	for _, prefix := range []string{"# ", "## ", "### "} {
		if strings.HasPrefix(line, prefix) {
			return strings.TrimPrefix(line, prefix), true
		}
	}
	return "", false
}

func splitChapters(md string) []chapter {
	var chapters []chapter
	var current *chapter

	for _, line := range strings.Split(md, "\n") {
		if title, ok := headingTitle(line); ok {
			if current != nil {
				chapters = append(chapters, *current)
			}
			current = &chapter{title: title}
			continue
		}
		if current == nil {
			current = &chapter{title: "Introduction"}
		}
		current.body += line + "\n"
	}
	if current != nil {
		chapters = append(chapters, *current)
	}

	return chapters
}

var voidElements = map[atom.Atom]bool{
	atom.Area: true, atom.Base: true, atom.Br: true, atom.Col: true,
	atom.Embed: true, atom.Hr: true, atom.Img: true, atom.Input: true,
	atom.Link: true, atom.Meta: true, atom.Source: true, atom.Track: true,
	atom.Wbr: true,
}

func renderXHTML(buf *bytes.Buffer, n *xhtml.Node) {
	switch n.Type {
	case xhtml.TextNode:
		xhtml.Render(buf, n)
		return
	case xhtml.ElementNode:
		buf.WriteByte('<')
		buf.WriteString(n.Data)
		for _, a := range n.Attr {
			buf.WriteByte(' ')
			buf.WriteString(a.Key)
			buf.WriteString(`="`)
			buf.WriteString(xhtml.EscapeString(a.Val))
			buf.WriteByte('"')
		}
		if voidElements[n.DataAtom] && n.FirstChild == nil {
			buf.WriteString(" />")
			return
		}
		buf.WriteByte('>')
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			renderXHTML(buf, c)
		}
		buf.WriteString("</")
		buf.WriteString(n.Data)
		buf.WriteByte('>')
	default:
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			renderXHTML(buf, c)
		}
	}
}

func htmlToXHTML(s string) string {
	nodes, err := xhtml.ParseFragment(strings.NewReader(s), &xhtml.Node{
		Type:     xhtml.ElementNode,
		Data:     "body",
		DataAtom: atom.Body,
	})
	if err != nil {
		return s
	}
	var buf bytes.Buffer
	for _, n := range nodes {
		renderXHTML(&buf, n)
	}
	return buf.String()
}

func mdToHTML(md string) string {
	var buf bytes.Buffer
	if err := renderMarkdown(md, &buf); err != nil {
		Fatal("render markdown", err)
	}
	return htmlToXHTML(buf.String())
}

var TransformMdToEpub FileTransformer = func(file File) (File, error) {
	if file.Type != TypeMD {
		return File{}, fmt.Errorf("expected md, got %q", file.Type)
	}
	if file.TextContent == "" {
		return File{}, fmt.Errorf("md file has no text content")
	}

	md := file.TextContent
	images := ExtractImagePaths(md)

	title := file.BasenameStripped
	chs := splitChapters(md)
	if len(chs) > 0 && chs[0].title != "Introduction" {
		title = chs[0].title
	}

	e, err := epub.NewEpub(title)
	if err != nil {
		return File{}, fmt.Errorf("create epub: %w", err)
	}

	cssTmp := filepath.Join(os.TempDir(), "tt-highlight.css")
	if err := os.WriteFile(cssTmp, []byte(highlightCSS), 0644); err != nil {
		return File{}, fmt.Errorf("write highlight css: %w", err)
	}
	defer os.Remove(cssTmp)

	cssPath, err := e.AddCSS(cssTmp, "highlight.css")
	if err != nil {
		return File{}, fmt.Errorf("add css: %w", err)
	}

	rewrite := map[string]string{}
	for _, imgURL := range images {
		fsPath, _ := url.PathUnescape(imgURL)
		if !filepath.IsAbs(fsPath) && file.Dir != "" {
			fsPath = filepath.Join(file.Dir, fsPath)
		}
		internalPath, err := e.AddImage(fsPath, "")
		if err != nil {
			continue
		}
		rewrite[imgURL] = internalPath
	}

	md = RewriteImagePaths(md, rewrite)
	chs = splitChapters(md)

	for _, ch := range chs {
		body := mdToHTML(ch.body)
		if _, err := e.AddSection(body, ch.title, "", cssPath); err != nil {
			return File{}, fmt.Errorf("add epub section: %w", err)
		}
	}

	tmpPath := filepath.Join(os.TempDir(), file.BasenameStripped+".epub")
	if err := e.Write(tmpPath); err != nil {
		return File{}, fmt.Errorf("write epub: %w", err)
	}

	data, err := os.ReadFile(tmpPath)
	if err != nil {
		return File{}, fmt.Errorf("read epub: %w", err)
	}
	os.Remove(tmpPath)

	return File{Type: TypeEPUB, BasenameStripped: file.BasenameStripped, BinaryContent: data}, nil
}
