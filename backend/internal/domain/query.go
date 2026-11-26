package domain

import "time"

type FileSort string

const (
	SortUploadDate FileSort = "uploadDate"
	SortFileName   FileSort = "fileName"
	SortFileSize   FileSort = "fileSize"
)

type FileQuery struct {
	Sort         FileSort
	Descending   bool
	NameContains string
	MIMEType     string
	From         *time.Time
	To           *time.Time
	AfterID      *FileID
	Offset       uint64
}
