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

	err := s.validateRequest(req)
	if err != nil {
		return nil, err
	}

	imageID := uuid.New().String()

	img, format, metadata, err := s.decodeImage(req)
	if err != nil {
		return nil, err
	}

	extension := filepath.Ext(req.Header.Filename)
	storedName := imageID + extension

	originalPath, err := s.saveOriginalImage(
		req,
		storedName,
	)
	if err != nil {
		return nil, err
	}

	resizedPath, resizedSize, err := s.resizeAndSaveImage(
		img,
		format,
		imageID,
		extension,
		req.Width,
		req.Height,
	)
	if err != nil {
		return nil, err
	}

	imageModel := s.buildImageModel(
		imageID,
		req,
		storedName,
		originalPath,
		resizedPath,
		resizedSize,
		metadata,
	)

	err = s.saveMetadata(ctx, imageModel)
	if err != nil {
		return nil, err
	}

	return &ResizeResponse{
		ImageID: imageID,
		Message: "Image resized successfully",
	}, nil
}

type imageMetadata struct {
	OriginalWidth  int
	OriginalHeight int

	OriginalSize int64

	MimeType string
}

func (s *service) validateRequest(
	req ResizeRequest,
) error {

	return utility.ValidateResizeRequest(
		req.File,
		req.Header,
		req.Width,
		req.Height,
	)
}

func (s *service) decodeImage(
	req ResizeRequest,
) (image.Image, string, *imageMetadata, error) {

	img, format, err := image.Decode(req.File)
	if err != nil {
		return nil, "", nil,
			fmt.Errorf("failed to decode image: %w", err)
	}

	bounds := img.Bounds()

	_, err = req.File.Seek(0, 0)
	if err != nil {
		return nil, "", nil,
			fmt.Errorf("failed to reset file pointer: %w", err)
	}

	return img,
		format,
		&imageMetadata{
			OriginalWidth:  bounds.Dx(),
			OriginalHeight: bounds.Dy(),
			OriginalSize:   req.Header.Size,
			MimeType:       "image/" + format,
		},
		nil
}

func (s *service) saveOriginalImage(
	req ResizeRequest,
	storedName string,
) (string, error) {

	path, err := s.storage.SaveOriginal(
		req.File,
		storedName,
	)

	if err != nil {
		return "",
			fmt.Errorf("failed to save original image: %w", err)
	}

	return path, nil
}


func (s *service) resizeAndSaveImage(
	img image.Image,
	format string,
	imageID string,
	extension string,
	width int,
	height int,
) (string, int64, error) {

	resized := imaging.Resize(
		img,
		width,
		height,
		imaging.Lanczos,
	)

	fileName := fmt.Sprintf(
		"%s_%dx%d%s",
		imageID,
		width,
		height,
		extension,
	)

	path, err := s.storage.SaveResized(
		resized,
		fileName,
		format,
	)
	if err != nil {
		return "", 0,
			fmt.Errorf("failed to save resized image: %w", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		return "", 0,
			fmt.Errorf("failed to get resized image info: %w", err)
	}

	return path, info.Size(), nil
}

func (s *service) buildImageModel(
	imageID string,
	req ResizeRequest,
	storedName string,
	originalPath string,
	resizedPath string,
	resizedSize int64,
	meta *imageMetadata,
) *Image {

	now := time.Now()

	return &Image{
		ID: imageID,

		OriginalName: req.Header.Filename,
		StoredName:   storedName,

		OriginalWidth:  meta.OriginalWidth,
		OriginalHeight: meta.OriginalHeight,

		ResizedWidth:  req.Width,
		ResizedHeight: req.Height,

		OriginalSize: meta.OriginalSize,
		ResizedSize:  resizedSize,

		MimeType: meta.MimeType,

		OriginalPath: originalPath,
		ResizedPath:  resizedPath,

		Status: "SUCCESS",

		CreatedAt: now,
		UpdatedAt: now,
	}
}

func (s *service) saveMetadata(
	ctx context.Context,
	image *Image,
) error {

	err := s.repo.SaveImage(
		ctx,
		image,
	)

	if err != nil {
		return fmt.Errorf(
			"failed to save image metadata: %w",
			err,
		)
	}

	return nil
}

