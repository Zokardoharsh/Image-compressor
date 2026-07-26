package images

import (
	"context"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"time"

	"github.com/disintegration/imaging"
	"github.com/google/uuid"

	"github.com/Zokardoharsh/Image-compressor/storage"
	"github.com/Zokardoharsh/Image-compressor/utility"
)

type Service interface {
	HealthCheck() string

	ResizeImage(
		ctx context.Context,
		req ResizeRequest,
	) (*ResizeResponse, error)
}

type service struct {
	repo    Repository
	storage storage.Storage
}

func NewService(
	repo Repository,
	storage storage.Storage,
) Service {
	return &service{
		repo:    repo,
		storage: storage,
	}
}

func (s *service) HealthCheck() string {
	return "Application is running"
}

func (s *service) ResizeImage(
	ctx context.Context,
	req ResizeRequest,
) (*ResizeResponse, error) {

	// Validate request
	err := utility.ValidateResizeRequest(
		req.File,
		req.Header,
		req.Width,
		req.Height,
	)
	if err != nil {
		return nil, err
	}

	// Generate Image ID
	imageID := uuid.New().String()

	// Decode image
	img, format, err := image.Decode(req.File)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	// Original image metadata
	bounds := img.Bounds()
	originalWidth := bounds.Dx()
	originalHeight := bounds.Dy()

	// Reset file pointer before saving
	_, err = req.File.Seek(0, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to reset file pointer: %w", err)
	}

	originalSize := req.Header.Size
	mimeType := "image/" + format

	// File names
	extension := filepath.Ext(req.Header.Filename)

	storedName := imageID + extension

	// Save original image
	originalPath, err := s.storage.SaveOriginal(
		req.File,
		storedName,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to save original image: %w", err)
	}

	// Resize image
	resizedImage := imaging.Resize(
		img,
		req.Width,
		req.Height,
		imaging.Lanczos,
	)

	// Save resized image
	resizedFileName := fmt.Sprintf(
		"%s_%dx%d%s",
		imageID,
		req.Width,
		req.Height,
		extension,
	)

	resizedPath, err := s.storage.SaveResized(
		resizedImage,
		resizedFileName,
		format,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to save resized image: %w", err)
	}

	// Get resized image size
	fileInfo, err := os.Stat(resizedPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get resized image info: %w", err)
	}

	resizedSize := fileInfo.Size()

	// Create image metadata
	imageModel := &Image{
		ID: imageID,

		OriginalName: req.Header.Filename,
		StoredName:   storedName,

		OriginalWidth:  originalWidth,
		OriginalHeight: originalHeight,

		ResizedWidth:  req.Width,
		ResizedHeight: req.Height,

		OriginalSize: originalSize,
		ResizedSize:  resizedSize,

		MimeType: mimeType,

		OriginalPath: originalPath,
		ResizedPath:  resizedPath,

		Status: "SUCCESS",

		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Save metadata in PostgreSQL
	err = s.repo.SaveImage(ctx, imageModel)
	if err != nil {
		return nil, fmt.Errorf("failed to save image metadata: %w", err)
	}

	// Return response
	return &ResizeResponse{
		ImageID: imageID,
		Message: "Image resized successfully",
	}, nil
}
