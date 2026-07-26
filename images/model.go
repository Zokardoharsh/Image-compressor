package images

import (
	"mime/multipart"
	"time"
)

type Image struct {
	ID string

	OriginalName string
	StoredName   string

	OriginalWidth  int
	OriginalHeight int

	ResizedWidth  int
	ResizedHeight int

	OriginalSize int64
	ResizedSize  int64

	MimeType string

	OriginalPath string
	ResizedPath  string

	Status string

	CreatedAt time.Time
	UpdatedAt time.Time
}

type ResizeRequest struct {
	File   multipart.File
	Header *multipart.FileHeader

	Width  int
	Height int
}

type ResizeResponse struct {
	ImageID string `json:"imageId"`
	Message string `json:"message"`
}