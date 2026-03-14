package main

import (
	"fmt"
	"os"
	"slices"

	"github.com/FalkZ/text-transform/transforms"
)

var debug = slices.Contains(os.Args, "--debug")

func main() {
	args := make([]string, 0, len(os.Args))
	for _, a := range os.Args {
		if a == "--debug" {
			continue
		}
		args = append(args, a)
	}

	if len(args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: tt [--debug] <in_path> <out_path>")
		os.Exit(1)
	}

	inPath, outPath := args[1], args[2]
	p := NewProgress()

	p.Step("Reading")
	inFile, outFile, err := readFile(inPath, outPath)
	if err != nil {
		transforms.Fatal("read file", err)
	}
	if inFile.TempDirPath != "" {
		defer os.RemoveAll(inFile.TempDirPath)
	}
	p.NextStep()

	p.Step("Transforming")
	transforms.OnProgress = p.Sub
	transformer := selectTransformer(inFile.Type)
	mdFile, err := transformer(inFile)
	if err != nil {
		transforms.Fatal("transform", err)
	}
	transforms.OnProgress = nil
	p.NextStep()

	p.Step("Writing")
	if err := writeFile(mdFile, outFile); err != nil {
		transforms.Fatal("write output", err)
	}

	p.Done()
}

func selectTransformer(t transforms.FileType) FileTransformer {
	switch t {
	case transforms.TypePDF:
		return transforms.TransformPdfToMd
	case transforms.TypeHTML:
		return transforms.TransformHtmlToMd
	case transforms.TypeMD:
		return transforms.TransformMdToMd
	case transforms.TypeTXT:
		return transforms.TransformTxtToMd
	default:
		fmt.Fprintf(os.Stderr, "tt: %q is not a supported input format\n", t)
		os.Exit(1)
		return nil
	}
}
