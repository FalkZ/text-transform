package transforms

import "fmt"

var TransformTxtToMd FileTransformer = func(file File) (File, error) {
	if file.Type != TypeTXT {
		return File{}, fmt.Errorf("expected txt, got %q", file.Type)
	}
	if file.TextContent == "" {
		return File{}, fmt.Errorf("txt file has no text content")
	}

	images := ExtractImagePaths(file.TextContent)
	return File{Type: TypeMD, BasenameStripped: file.BasenameStripped, Dir: file.Dir, TextContent: file.TextContent, ImagePaths: images}, nil
}
