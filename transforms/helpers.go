package transforms

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/text"
)

func Fatal(msg string, err error) {
	fmt.Fprintf(os.Stderr, "tt: %s: %v\n", msg, err)
	os.Exit(1)
}

func renderMarkdown(md string, w io.Writer) error {
	gm := goldmark.New(
		goldmark.WithExtensions(
			extension.Table,
			extension.Strikethrough,
			extension.TaskList,
			&treeSitterExtension{},
		),
	)
	return gm.Convert([]byte(md), w)
}

type imgNode struct {
	dest       string
	start, end int
}

func findImageNodes(md string) []imgNode {
	source := []byte(md)
	reader := text.NewReader(source)
	parser := goldmark.DefaultParser()
	doc := parser.Parse(reader)

	var nodes []imgNode
	cursor := 0
	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		img, ok := n.(*ast.Image)
		if !ok {
			return ast.WalkContinue, nil
		}
		dest := string(img.Destination)
		var altBuf strings.Builder
		for c := img.FirstChild(); c != nil; c = c.NextSibling() {
			if t, ok := c.(*ast.Text); ok {
				altBuf.Write(t.Segment.Value(source))
			}
		}
		raw := fmt.Sprintf("![%s](%s)", altBuf.String(), dest)
		pos := bytes.Index(source[cursor:], []byte(raw))
		if pos >= 0 {
			nodes = append(nodes, imgNode{dest: dest, start: cursor + pos, end: cursor + pos + len(raw)})
			cursor = cursor + pos + len(raw)
		}
		return ast.WalkContinue, nil
	})
	return nodes
}

func ExtractImagePaths(md string) []string {
	nodes := findImageNodes(md)
	seen := map[string]bool{}
	var paths []string
	for _, n := range nodes {
		if strings.HasPrefix(n.dest, "data:") || strings.HasPrefix(n.dest, "http://") || strings.HasPrefix(n.dest, "https://") || seen[n.dest] {
			continue
		}
		seen[n.dest] = true
		paths = append(paths, n.dest)
	}
	return paths
}

func StripURLImages(md string) string {
	nodes := findImageNodes(md)
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].start > nodes[j].start })
	b := []byte(md)
	for _, n := range nodes {
		if strings.HasPrefix(n.dest, "http://") || strings.HasPrefix(n.dest, "https://") {
			b = append(b[:n.start], b[n.end:]...)
		}
	}
	return string(b)
}

func RewriteImagePaths(md string, rewrite map[string]string) string {
	nodes := findImageNodes(md)
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].start > nodes[j].start })
	b := []byte(md)
	for _, n := range nodes {
		newPath, ok := rewrite[n.dest]
		if !ok {
			continue
		}
		orig := string(b[n.start:n.end])
		replaced := strings.Replace(orig, "]("+n.dest+")", "]("+newPath+")", 1)
		b = append(b[:n.start], append([]byte(replaced), b[n.end:]...)...)
	}
	return string(b)
}
