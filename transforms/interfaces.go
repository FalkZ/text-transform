package transforms

type FileType string

const (
	TypePDF  FileType = "pdf"
	TypeHTML FileType = "html"
	TypeMD   FileType = "md"
	TypeTXT  FileType = "txt"
	TypeEPUB FileType = "epub"
)

type File struct {
	Type FileType
	// file name without extension
	BasenameStripped string
	Dir              string
	BinaryContent    []byte
	TextContent      string
	ImagePaths       []string
	TempDirPath      string
}

type OutFile struct {
	Type FileType
	// file name without extension
	BasenameStripped string
	Dir              string
}

type FileTransformer func(file File) (File, error)

type ProgressFunc func(current, total int)

var OnProgress ProgressFunc
