package transforms

import "fmt"

var TransformMdToMd FileTransformer = func(file File) (File, error) {
	if file.Type != TypeMD {
		return File{}, fmt.Errorf("expected md, got %q", file.Type)
	}
	if file.TextContent == "" {
		return File{}, fmt.Errorf("md file has no text content")
	}

	images := ExtractImagePaths(file.TextContent)
	return File{Type: TypeMD, BasenameStripped: file.BasenameStripped, Dir: file.Dir, TextContent: file.TextContent, ImagePaths: images}, nil
}
