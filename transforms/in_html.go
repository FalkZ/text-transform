package transforms

import (
	"bytes"
	"fmt"
	"sort"
	"strings"

	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/base"
	"github.com/JohannesKaufmann/html-to-markdown/v2/plugin/commonmark"
	readability "github.com/go-shiori/go-readability"
	"golang.org/x/net/html"
)

var TransformHtmlToMd FileTransformer = func(file File) (File, error) {
	if file.Type != TypeHTML {
		return File{}, fmt.Errorf("expected html, got %q", file.Type)
	}
	if file.TextContent == "" {
		return File{}, fmt.Errorf("html file has no text content")
	}

	data := []byte(file.TextContent)
	article, readErr := readability.FromReader(bytes.NewReader(data), nil)

	var htmlContent string
	var title string
	if readErr == nil && article.Content != "" {
		htmlContent = article.Content
		title = article.Title
	} else {
		htmlContent = file.TextContent
	}

	conv := converter.NewConverter(
		converter.WithPlugins(
			base.NewBasePlugin(),
			commonmark.NewCommonmarkPlugin(),
		),
	)
	conv.Register.PreRenderer(promoteCodeLangAttrs, 100)

	md, err := conv.ConvertString(htmlContent)
	if err != nil {
		return File{}, fmt.Errorf("convert html: %w", err)
	}

	md = stripFileScheme(md)

	if title != "" {
		md = "# " + title + "\n\n" + md
	}

	images := ExtractImagePaths(md)
	return File{Type: TypeMD, BasenameStripped: file.BasenameStripped, Dir: file.Dir, TextContent: md, ImagePaths: images}, nil
}

// promoteCodeLangAttrs walks the DOM and converts data-language/data-lang
// attributes on <code>/<pre> elements into class="language-*" so the
// html-to-markdown library picks them up as fenced code block info strings.
func promoteCodeLangAttrs(_ converter.Context, doc *html.Node) {
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && (n.Data == "code" || n.Data == "pre") {
			if !hasLangClass(n) {
				if lang := getDataLang(n); lang != "" {
					n.Attr = append(n.Attr, html.Attribute{Key: "class", Val: "language-" + lang})
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
}

func hasLangClass(n *html.Node) bool {
	for _, a := range n.Attr {
		if a.Key == "class" && (strings.Contains(a.Val, "language-") || strings.Contains(a.Val, "lang-")) {
			return true
		}
	}
	return false
}

func getDataLang(n *html.Node) string {
	for _, a := range n.Attr {
		if (a.Key == "data-language" || a.Key == "data-lang") && a.Val != "" {
			return a.Val
		}
	}
	return ""
}

func stripFileScheme(md string) string {
	nodes := findImageNodes(md)
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].start > nodes[j].start })
	b := []byte(md)
	for _, n := range nodes {
		if !strings.HasPrefix(n.dest, "file://") {
			continue
		}
		newDest := strings.TrimPrefix(n.dest, "file://")
		orig := string(b[n.start:n.end])
		replaced := strings.Replace(orig, "]("+n.dest+")", "]("+newDest+")", 1)
		b = append(b[:n.start], append([]byte(replaced), b[n.end:]...)...)
	}
	return string(b)
}
