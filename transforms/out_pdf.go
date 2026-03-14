package transforms

import (
	"fmt"
	"io"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
	"github.com/go-rod/rod/lib/utils"
)

var TransformHtmlToPdf FileTransformer = func(file File) (File, error) {
	if file.Type != TypeHTML {
		return File{}, fmt.Errorf("expected html, got %q", file.Type)
	}
	if file.TextContent == "" {
		return File{}, fmt.Errorf("html file has no text content")
	}

	u := launcher.New().Headless(true).Logger(io.Discard).MustLaunch()
	browser := rod.New().ControlURL(u).Logger(utils.LoggerQuiet).MustConnect()
	defer browser.MustClose()

	page := browser.MustPage("")
	page.MustSetDocumentContent(file.TextContent)
	page.MustWaitStable()

	pdf, err := page.PDF(&proto.PagePrintToPDF{
		PrintBackground: true,
		MarginTop:       floatPtr(0.4),
		MarginBottom:    floatPtr(0.4),
		MarginLeft:      floatPtr(0.4),
		MarginRight:     floatPtr(0.4),
	})
	if err != nil {
		return File{}, fmt.Errorf("print to pdf: %w", err)
	}

	buf, err := io.ReadAll(pdf)
	if err != nil {
		return File{}, fmt.Errorf("read pdf: %w", err)
	}

	return File{
		Type:          TypePDF,
		BasenameStripped: file.BasenameStripped,
		BinaryContent: buf,
		ImagePaths:    file.ImagePaths,
		Dir:           file.Dir,
	}, nil
}

func floatPtr(v float64) *float64 {
	return &v
}
