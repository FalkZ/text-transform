package main

import (
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/FalkZ/text-transform/transforms"
)

var readFile FileReader = func(file string, out string) (File, OutFile, error) {
	var inFile File

	if strings.HasPrefix(file, "http://") || strings.HasPrefix(file, "https://") {
		f, err := fetchHTTP(file)
		if err != nil {
			return File{}, OutFile{}, err
		}
		inFile = f
	} else {
		f, err := readLocal(file)
		if err != nil {
			return File{}, OutFile{}, err
		}
		inFile = f
	}

	tmpDir, err := os.MkdirTemp("", "tt-*")
	if err != nil {
		return File{}, OutFile{}, fmt.Errorf("create temp dir: %w", err)
	}
	inFile.TempDirPath = tmpDir

	outAbs, err := filepath.Abs(out)
	if err != nil {
		return File{}, OutFile{}, err
	}
	outExt := strings.ToLower(filepath.Ext(outAbs))
	outName := strings.TrimSuffix(filepath.Base(outAbs), outExt)

	outFile := OutFile{
		Type:             extToFileType(outExt),
		BasenameStripped: outName,
		Dir:              filepath.Dir(outAbs),
	}

	return inFile, outFile, nil
}

var mimeToExt = map[string]string{
	"application/pdf": ".pdf",
	"text/html":       ".html",
	"text/markdown":   ".md",
	"text/plain":      ".txt",
}

func fetchHTTP(url string) (File, error) {
	resp, err := http.Get(url)
	if err != nil {
		return File{}, fmt.Errorf("fetch %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return File{}, fmt.Errorf("fetch %s: HTTP %d", url, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return File{}, fmt.Errorf("fetch %s: %w", url, err)
	}

	ext := ".html"
	ct := resp.Header.Get("Content-Type")
	if ct != "" {
		mediaType, _, _ := mime.ParseMediaType(ct)
		if e, ok := mimeToExt[mediaType]; ok {
			ext = e
		}
	}

	fileType := extToFileType(ext)

	inFile := File{
		Type:             fileType,
		BasenameStripped: "fetched",
		Dir:              "",
	}

	if fileType == transforms.TypePDF {
		inFile.BinaryContent = body
	} else {
		inFile.TextContent = string(body)
	}

	return inFile, nil
}

func readLocal(file string) (File, error) {
	absPath, err := filepath.Abs(file)
	if err != nil {
		return File{}, err
	}

	ext := strings.ToLower(filepath.Ext(absPath))
	name := strings.TrimSuffix(filepath.Base(absPath), ext)
	fileType := extToFileType(ext)

	inFile := File{
		Type:             fileType,
		BasenameStripped: name,
		Dir:              filepath.Dir(absPath),
	}

	switch fileType {
	case transforms.TypePDF:
		data, err := os.ReadFile(absPath)
		if err != nil {
			return File{}, err
		}
		inFile.BinaryContent = data
	default:
		data, err := os.ReadFile(absPath)
		if err != nil {
			return File{}, err
		}
		inFile.TextContent = string(data)
	}

	return inFile, nil
}

func extToFileType(ext string) transforms.FileType {
	switch ext {
	case ".pdf":
		return transforms.TypePDF
	case ".html", ".htm":
		return transforms.TypeHTML
	case ".md", ".markdown":
		return transforms.TypeMD
	case ".txt":
		return transforms.TypeTXT
	case ".epub":
		return transforms.TypeEPUB
	default:
		fmt.Fprintf(os.Stderr, "tt: %q is not a supported format\n", ext)
		os.Exit(1)
		return ""
	}
}
