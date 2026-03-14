package transforms

import "regexp"

var pdfHackLabelRe = regexp.MustCompile(`^#\d+\b`)

const (
	pdfLineHeightMultiplier = 1.5
	pdfMinLineHeight        = 16.0
	pdfFontSizeTolerance    = 1.0
	pdfLeftMarginTolerance  = 10.0
	pdfHeadingH1Ratio       = 2.0
	pdfHeadingH2Ratio       = 1.5
	pdfHeadingH3Ratio       = 1.2
)
