package utility

import (
	"fmt"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
)

var supportedExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".webp": true,
}

var supportedMimeTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

// ValidateResizeRequest validates all inputs required for image resizing.
func ValidateResizeRequest(
	file multipart.File,
	header *multipart.FileHeader,
	width int,
	height int,
) error {

	// Validate file
	if file == nil {
		return fmt.Errorf("image file is required")
	}

	// Validate header
	if header == nil {
		return fmt.Errorf("file header is required")
	}

	// Validate width
	if width <= 0 {
		return fmt.Errorf("width must be greater than zero")
	}

	// Validate height
	if height <= 0 {
		return fmt.Errorf("height must be greater than zero")
	}

	// Validate file extension
	extension := strings.ToLower(filepath.Ext(header.Filename))

	if !supportedExtensions[extension] {
		return fmt.Errorf("unsupported file extension: %s", extension)
	}

	// Read first 512 bytes
	buffer := make([]byte, 512)

	n, err := file.Read(buffer)
	if err != nil {
		return fmt.Errorf("failed to read uploaded file: %w", err)
	}

	// Detect actual content type
	contentType := http.DetectContentType(buffer[:n])

	if !supportedMimeTypes[contentType] {
		return fmt.Errorf("unsupported image type: %s", contentType)
	}

	// Reset file pointer
	_, err = file.Seek(0, 0)
	if err != nil {
		return fmt.Errorf("failed to reset file pointer: %w", err)
	}

	return nil
}