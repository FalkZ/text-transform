package main

import (
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/FalkZ/text-transform/transforms"
	"github.com/bitfield/checkepub"
)

var writeFile FileWriter = func(file File, out OutFile) error {
	outPath := filepath.Join(out.Dir, out.BasenameStripped+"."+string(out.Type))

	switch out.Type {
	case transforms.TypeMD, transforms.TypeTXT:
		return writeMarkdownWithAssets(outPath, file.TextContent, file.ImagePaths, file.Dir)
	case transforms.TypeHTML:
		htmlFile, err := transforms.TransformMdToHtml(file)
		if err != nil {
			return err
		}
		return writeMarkdownWithAssets(outPath, htmlFile.TextContent, file.ImagePaths, file.Dir)
	case transforms.TypePDF:
		htmlFile, err := transforms.TransformMdToHtml(file)
		if err != nil {
			return err
		}
		pdfFile, err := transforms.TransformHtmlToPdf(htmlFile)
		if err != nil {
			return err
		}
		return os.WriteFile(outPath, pdfFile.BinaryContent, 0644)
	case transforms.TypeEPUB:
		epubFile, err := transforms.TransformMdToEpub(file)
		if err != nil {
			return err
		}
		if err := os.WriteFile(outPath, epubFile.BinaryContent, 0644); err != nil {
			return err
		}
		if debug {
			result, err := checkepub.Check(outPath)
			if err != nil {
				return fmt.Errorf("epub validation: %w", err)
			}
			if result.Status != checkepub.StatusValid {
				return fmt.Errorf("epub validation failed: %s", result)
			}
		}
		return nil
	default:
		return fmt.Errorf("%q is not a supported output format", out.Type)
	}
}

func writeMarkdownWithAssets(outPath string, md string, imagePaths []string, srcDir string) error {
	if len(imagePaths) == 0 {
		return os.WriteFile(outPath, []byte(md), 0644)
	}

	ext := filepath.Ext(outPath)
	dirName := outPath[:len(outPath)-len(ext)]
	outDir, err := filepath.Abs(dirName)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return err
	}

	rewrite := map[string]string{}
	usedNames := map[string]int{}
	for _, imgPath := range imagePaths {
		fsPath, _ := url.PathUnescape(imgPath)
		if !filepath.IsAbs(fsPath) && srcDir != "" {
			fsPath = filepath.Join(srcDir, fsPath)
		}
		if _, err := os.Stat(fsPath); err != nil {
			fmt.Fprintf(os.Stderr, "tt: skip missing image: %s\n", fsPath)
			continue
		}
		ext := filepath.Ext(fsPath)
		base := strings.TrimSuffix(filepath.Base(fsPath), ext)
		normalized := normalizeImageName(base) + strings.ToLower(ext)

		name := strings.TrimSuffix(normalized, filepath.Ext(normalized))
		nameExt := filepath.Ext(normalized)
		if count, ok := usedNames[normalized]; ok {
			usedNames[normalized] = count + 1
			normalized = fmt.Sprintf("%s-%d%s", name, count+1, nameExt)
		} else {
			usedNames[normalized] = 1
		}

		destPath := filepath.Join(outDir, normalized)
		if err := copyFile(fsPath, destPath); err != nil {
			fmt.Fprintf(os.Stderr, "tt: copy image %s: %v\n", fsPath, err)
			continue
		}
		rewrite[imgPath] = normalized
	}

	md = transforms.RewriteImagePaths(md, rewrite)

	mdPath := filepath.Join(outDir, filepath.Base(dirName)+ext)
	return os.WriteFile(mdPath, []byte(md), 0644)
}

var umlauts = strings.NewReplacer(
	"ä", "ae", "ö", "oe", "ü", "ue",
	"Ä", "ae", "Ö", "oe", "Ü", "ue",
	"ß", "ss",
)

var nonAlphanumRe = regexp.MustCompile(`[^a-z0-9-]+`)
var multiDash = regexp.MustCompile(`-{2,}`)

func normalizeImageName(name string) string {
	name = umlauts.Replace(name)
	name = strings.ToLower(name)
	name = strings.ReplaceAll(name, " ", "-")
	name = strings.ReplaceAll(name, "_", "-")
	name = nonAlphanumRe.ReplaceAllString(name, "")
	name = multiDash.ReplaceAllString(name, "-")
	name = strings.Trim(name, "-")
	if name == "" {
		name = "image"
	}
	return name
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}
