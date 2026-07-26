package storage

import (
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
)

type Storage interface {
	SaveOriginal(
		file multipart.File,
		fileName string,
	) (string, error)

	SaveResized(
		img image.Image,
		fileName string,
		format string,
	) (string, error)

	Read(path string) ([]byte, error)

	Delete(path string) error
}

type localStorage struct{}

func NewLocalStorage() Storage {
	return &localStorage{}
}

func (l *localStorage) SaveOriginal(
	file multipart.File,
	fileName string,
) (string, error) {

	path := filepath.Join(
		"storage",
		"uploads",
		"original",
		fileName,
	)

	if err := os.MkdirAll(filepath.Dir(path), os.ModePerm); err != nil {
		return "", err
	}

	dst, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	_, err = io.Copy(dst, file)
	if err != nil {
		return "", err
	}

	return path, nil
}

func (l *localStorage) SaveResized(
	img image.Image,
	fileName string,
	format string,
) (string, error) {

	path := filepath.Join(
		"storage",
		"uploads",
		"resized",
		fileName,
	)

	if err := os.MkdirAll(filepath.Dir(path), os.ModePerm); err != nil {
		return "", err
	}

	file, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	switch format {

	case "jpeg", "jpg":
		err = jpeg.Encode(file, img, &jpeg.Options{
			Quality: 95,
		})

	case "png":
		err = png.Encode(file, img)

	default:
		return "", fmt.Errorf("unsupported image format: %s", format)
	}

	if err != nil {
		return "", err
	}

	return path, nil
}

func (l *localStorage) Read(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func (l *localStorage) Delete(path string) error {
	return os.Remove(path)
}

