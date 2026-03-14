package transforms

import (
	"html"
	"strings"

	"github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
)

var captureClassMap = map[string]string{
	"keyword":          "pl-k",
	"string":           "pl-s",
	"comment":          "pl-c",
	"constant":         "pl-c1",
	"constant.builtin": "pl-c1",
	"number":           "pl-c1",
	"boolean":          "pl-c1",
	"function":         "pl-en",
	"function.builtin": "pl-en",
	"constructor":      "pl-en",
	"variable":         "pl-v",
	"property":         "pl-v",
	"type":             "pl-e",
	"type.builtin":     "pl-e",
	"attribute":        "pl-e",
	"tag":              "pl-ent",
	"module":           "pl-smi",
	"operator":         "pl-k",
	"escape":           "pl-cce",
	"string.escape":    "pl-cce",
	"punctuation.bracket": "pl-ba",
	"error":            "pl-ii",
}

var langAliases = map[string]string{
	"js":         "x.js",
	"javascript": "x.js",
	"ts":         "x.ts",
	"typescript": "x.ts",
	"go":         "x.go",
	"golang":     "x.go",
	"py":         "x.py",
	"python":     "x.py",
	"rb":         "x.rb",
	"ruby":       "x.rb",
	"rs":         "x.rs",
	"rust":       "x.rs",
	"sh":         "x.sh",
	"bash":       "x.sh",
	"shell":      "x.sh",
	"zsh":        "x.sh",
	"c":          "x.c",
	"cpp":        "x.cpp",
	"c++":        "x.cpp",
	"java":       "x.java",
	"json":       "x.json",
	"yaml":       "x.yaml",
	"yml":        "x.yaml",
	"toml":       "x.toml",
	"html":       "x.html",
	"css":        "x.css",
	"sql":        "x.sql",
	"lua":        "x.lua",
	"swift":      "x.swift",
	"kotlin":     "x.kt",
	"scala":      "x.scala",
	"php":        "x.php",
	"r":          "x.r",
	"jsx":        "x.jsx",
	"tsx":        "x.tsx",
	"md":         "x.md",
	"markdown":   "x.md",
	"xml":        "x.xml",
	"dockerfile": "Dockerfile",
	"docker":     "Dockerfile",
	"makefile":   "Makefile",
	"make":       "Makefile",
	"hcl":        "x.hcl",
	"terraform":  "x.tf",
	"tf":         "x.tf",
	"zig":        "x.zig",
	"elixir":     "x.ex",
	"ex":         "x.ex",
	"svelte":     "x.svelte",
	"vue":        "x.vue",
}

var captureClass = func() func(string) string {
	return func(capture string) string {
		if cls, ok := captureClassMap[capture]; ok {
			return cls
		}
		if dot := strings.IndexByte(capture, '.'); dot >= 0 {
			if cls, ok := captureClassMap[capture[:dot]]; ok {
				return cls
			}
		}
		return ""
	}
}()

var highlightCode = func(lang string, source []byte) string {
	filename, ok := langAliases[strings.ToLower(lang)]
	if !ok {
		filename = "x." + lang
	}

	entry := grammars.DetectLanguage(filename)
	if entry == nil {
		return html.EscapeString(string(source))
	}

	hl, err := gotreesitter.NewHighlighter(entry.Language(), entry.HighlightQuery)
	if err != nil {
		return html.EscapeString(string(source))
	}

	ranges := hl.Highlight(source)
	if len(ranges) == 0 {
		return html.EscapeString(string(source))
	}

	var b strings.Builder
	pos := uint32(0)
	for _, r := range ranges {
		if r.StartByte > pos {
			b.WriteString(html.EscapeString(string(source[pos:r.StartByte])))
		}
		cls := captureClass(r.Capture)
		text := html.EscapeString(string(source[r.StartByte:r.EndByte]))
		if cls != "" {
			b.WriteString("<span class=\"")
			b.WriteString(cls)
			b.WriteString("\">")
			b.WriteString(text)
			b.WriteString("</span>")
		} else {
			b.WriteString(text)
		}
		pos = r.EndByte
	}
	if pos < uint32(len(source)) {
		b.WriteString(html.EscapeString(string(source[pos:])))
	}
	return b.String()
}

type treeSitterRenderer struct{}

func (r *treeSitterRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindFencedCodeBlock, r.renderFencedCodeBlock)
}

func (r *treeSitterRenderer) renderFencedCodeBlock(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	n := node.(*ast.FencedCodeBlock)
	lang := ""
	if info := n.Info; info != nil {
		lang = strings.Fields(string(info.Text(source)))[0]
	}

	var code []byte
	for i := 0; i < n.Lines().Len(); i++ {
		line := n.Lines().At(i)
		code = append(code, line.Value(source)...)
	}

	_, _ = w.WriteString("<pre><code")
	if lang != "" {
		_, _ = w.WriteString(" class=\"language-")
		_, _ = w.WriteString(html.EscapeString(lang))
		_, _ = w.WriteString("\"")
	}
	_, _ = w.WriteString(">")
	if lang != "" {
		_, _ = w.WriteString(highlightCode(lang, code))
	} else {
		_, _ = w.WriteString(html.EscapeString(string(code)))
	}
	_, _ = w.WriteString("</code></pre>\n")
	return ast.WalkContinue, nil
}

type treeSitterExtension struct{}

func (e *treeSitterExtension) Extend(m goldmark.Markdown) {
	m.Renderer().AddOptions(renderer.WithNodeRenderers(
		util.Prioritized(&treeSitterRenderer{}, 0),
	))
}
