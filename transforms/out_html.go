package transforms

import (
	"bytes"
	_ "embed"
	"fmt"
)

//go:embed assets/github-markdown.css
var githubMarkdownCSS string

var TransformMdToHtml FileTransformer = func(file File) (File, error) {
	if file.Type != TypeMD {
		return File{}, fmt.Errorf("expected md, got %q", file.Type)
	}
	if file.TextContent == "" {
		return File{}, fmt.Errorf("md file has no text content")
	}

	var body bytes.Buffer
	if err := renderMarkdown(file.TextContent, &body); err != nil {
		return File{}, fmt.Errorf("render markdown: %w", err)
	}

	out := "<!doctype html>\n<html>\n<head>\n" +
		"<meta charset=\"utf-8\">\n" +
		"<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n" +
		"<style>\n" + githubMarkdownCSS + "\n</style>\n" +
		"</head>\n" +
		"<body class=\"markdown-body\" style=\"max-width:980px;margin:0 auto;padding:32px\">\n" +
		body.String() +
		"</body>\n</html>\n"

	return File{
		Type:        TypeHTML,
		BasenameStripped: file.BasenameStripped,
		TextContent: out,
		ImagePaths:  file.ImagePaths,
		Dir:         file.Dir,
	}, nil
}
