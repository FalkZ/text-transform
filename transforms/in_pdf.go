package transforms

import (
	"encoding/base64"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	fitz "github.com/gen2brain/go-fitz"
	"golang.org/x/net/html"
)

var mimeExts = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/gif":  ".gif",
	"image/webp": ".webp",
	"image/bmp":  ".bmp",
	"image/tiff": ".tiff",
	"image/svg+xml": ".svg",
}

func extractDataImage(src, tmpDir string, idx *int) string {
	parts := strings.SplitN(strings.TrimPrefix(src, "data:"), ";base64,", 2)
	if len(parts) != 2 {
		return ""
	}
	ext := mimeExts[parts[0]]
	if ext == "" {
		ext = ".png"
	}
	data, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return ""
	}
	*idx++
	name := fmt.Sprintf("img_%03d%s", *idx, ext)
	path := filepath.Join(tmpDir, name)
	if os.WriteFile(path, data, 0644) != nil {
		return ""
	}
	return path
}

type pdfLine struct {
	top      float64
	left     float64
	fontSize float64
	text     string
}

type annotatedLine struct {
	line       pdfLine
	page       int
	pageHeight float64
}

func parseStylePt(style, key string) float64 {
	for _, pair := range strings.Split(style, ";") {
		parts := strings.SplitN(strings.TrimSpace(pair), ":", 2)
		if len(parts) == 2 && strings.TrimSpace(parts[0]) == key {
			v := strings.TrimSuffix(strings.TrimSpace(parts[1]), "pt")
			f, _ := strconv.ParseFloat(v, 64)
			return f
		}
	}
	return 0
}

func extractPageHeight(doc *html.Node) float64 {
	var find func(*html.Node) float64
	find = func(n *html.Node) float64 {
		if n.Type == html.ElementNode && n.Data == "div" {
			if h := parseStylePt(attrVal(n, "style"), "height"); h > 0 {
				return h
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if h := find(c); h > 0 {
				return h
			}
		}
		return 0
	}
	return find(doc)
}

func extractLines(pageHTML string, tmpDir string, imgIdx *int) ([]pdfLine, float64) {
	doc, err := html.Parse(strings.NewReader(pageHTML))
	if err != nil {
		return nil, 0
	}

	pageHeight := extractPageHeight(doc)

	var lines []pdfLine
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "img" {
			src := attrVal(n, "src")
			if strings.HasPrefix(src, "data:") {
				src = strings.ReplaceAll(src, "\n", "")
				src = strings.ReplaceAll(src, "\r", "")
				if path := extractDataImage(src, tmpDir, imgIdx); path != "" {
					lines = append(lines, pdfLine{text: fmt.Sprintf("![image](%s)", path)})
				}
			}
			return
		}
		if n.Type == html.ElementNode && n.Data == "p" {
			style := attrVal(n, "style")
			top := parseStylePt(style, "top")
			left := parseStylePt(style, "left")

			var fontSize float64
			var texts []string
			var walkSpans func(*html.Node)
			walkSpans = func(c *html.Node) {
				if c.Type == html.ElementNode && c.Data == "span" {
					s := attrVal(c, "style")
					fs := parseStylePt(s, "font-size")
					if fs > fontSize {
						fontSize = fs
					}
				}
				if c.Type == html.TextNode {
					t := strings.TrimSpace(c.Data)
					if t != "" {
						texts = append(texts, t)
					}
				}
				for ch := c.FirstChild; ch != nil; ch = ch.NextSibling {
					walkSpans(ch)
				}
			}
			walkSpans(n)

			text := strings.Join(texts, " ")
			if text != "" {
				lines = append(lines, pdfLine{top: top, left: left, fontSize: fontSize, text: text})
			}
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return lines, pageHeight
}

func attrVal(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

var TransformPdfToMd FileTransformer = func(file File) (File, error) {
	if file.Type != TypePDF {
		return File{}, fmt.Errorf("expected pdf, got %q", file.Type)
	}
	if len(file.BinaryContent) == 0 {
		return File{}, fmt.Errorf("pdf file has no binary content")
	}

	doc, err := fitz.NewFromMemory(file.BinaryContent)
	if err != nil {
		return File{}, fmt.Errorf("open pdf: %w", err)
	}
	defer doc.Close()

	tmpDir := file.TempDirPath
	imgIdx := 0

	var raw []annotatedLine
	numPages := doc.NumPage()
	for i := 0; i < numPages; i++ {
		pageHTML, err := doc.HTML(i, false)
		if err != nil {
			return File{}, fmt.Errorf("extract pdf page: %w", err)
		}
		pageLines, pageHeight := extractLines(pageHTML, tmpDir, &imgIdx)
		for _, l := range pageLines {
			raw = append(raw, annotatedLine{line: l, page: i, pageHeight: pageHeight})
		}
		if OnProgress != nil {
			OnProgress(i+1, numPages)
		}
	}

	if len(raw) == 0 {
		return File{Type: TypeMD, BasenameStripped: file.BasenameStripped, TextContent: ""}, nil
	}

	bodySize := detectBodyFontSize(raw)

	var blocks []string
	var current []string
	var prev annotatedLine
	flush := func() {
		if len(current) > 0 {
			blocks = append(blocks, strings.Join(current, " "))
			current = nil
		}
	}

	for i, al := range raw {
		line := al.line

		heading := headingLevel(line.fontSize, bodySize)

		if heading > 0 {
			if pdfHackLabelRe.MatchString(line.text) {
				flush()
				current = append(current, `\`+line.text)
				prev = al
				continue
			}
			flush()
			blocks = append(blocks, fmt.Sprintf("%s %s", strings.Repeat("#", heading), line.text))
			prev = al
			continue
		}

		if i == 0 {
			current = append(current, line.text)
			prev = al
			continue
		}

		sameFontSize := math.Abs(line.fontSize-prev.line.fontSize) < pdfFontSizeTolerance
		crossPage := al.page != prev.page

		var sameParagraph bool
		if crossPage {
			sameParagraph = sameFontSize && math.Abs(line.left-prev.line.left) < pdfLeftMarginTolerance
		} else {
			gap := line.top - prev.line.top
			lineHeight := math.Max(prev.line.fontSize*pdfLineHeightMultiplier, pdfMinLineHeight)
			sameParagraph = gap > 0 && gap < lineHeight && sameFontSize
		}

		if sameParagraph {
			current = joinLines(current, line.text)
		} else {
			flush()
			current = append(current, line.text)
		}
		prev = al
	}
	flush()

	if meta := doc.Metadata(); meta["title"] != "" {
		title := meta["title"]
		norm := strings.ToLower(strings.TrimSpace(title))
		var deduped []string
		for _, b := range blocks {
			if strings.HasPrefix(b, "# ") {
				h1 := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(b, "# ")))
				if h1 == norm || strings.Contains(h1, norm) || strings.Contains(norm, h1) {
					continue
				}
			}
			deduped = append(deduped, b)
		}
		blocks = append([]string{"# " + title}, deduped...)
	}

	md := strings.Join(blocks, "\n\n")

	md = strings.ReplaceAll(md, "\x00", "")
	for _, pair := range [][2]string{{"\ufb00", "ff"}, {"\ufb01", "fi"}, {"\ufb02", "fl"}, {"\ufb03", "ffi"}, {"\ufb04", "ffl"}} {
		md = strings.ReplaceAll(md, pair[0], pair[1])
	}

	images := ExtractImagePaths(md)
	return File{Type: TypeMD, BasenameStripped: file.BasenameStripped, Dir: file.Dir, TextContent: md, ImagePaths: images}, nil
}

func joinLines(current []string, text string) []string {
	if len(current) == 0 {
		return []string{text}
	}
	last := current[len(current)-1]
	if strings.HasSuffix(last, "-") {
		current[len(current)-1] = last[:len(last)-1] + text
	} else {
		current = append(current, text)
	}
	return current
}

func detectBodyFontSize(lines []annotatedLine) float64 {
	counts := map[float64]int{}
	for _, al := range lines {
		if al.line.fontSize > 0 {
			rounded := math.Round(al.line.fontSize*10) / 10
			counts[rounded]++
		}
	}
	var best float64
	var bestCount int
	for size, count := range counts {
		if count > bestCount {
			best = size
			bestCount = count
		}
	}
	return best
}


func headingLevel(fontSize, bodySize float64) int {
	if bodySize <= 0 || fontSize <= 0 {
		return 0
	}
	ratio := fontSize / bodySize
	switch {
	case ratio >= pdfHeadingH1Ratio:
		return 1
	case ratio >= pdfHeadingH2Ratio:
		return 2
	case ratio >= pdfHeadingH3Ratio:
		return 3
	default:
		return 0
	}
}
