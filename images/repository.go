package images

import (
	"context"
	"database/sql"
)

type Repository interface {
	SaveImage(ctx context.Context, image *Image) error

	GetImageByID(ctx context.Context, id string) (*Image, error)
}

type repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &repository{
		db: db,
	}
}

func (r *repository) SaveImage(ctx context.Context, image *Image) error {

	query := `
	INSERT INTO images (
		id,
		original_name,
		stored_name,
		original_width,
		original_height,
		resized_width,
		resized_height,
		original_size,
		resized_size,
		mime_type,
		original_path,
		resized_path,
		status,
		created_at,
		updated_at
	)
	VALUES (
		$1,$2,$3,$4,$5,
		$6,$7,$8,$9,$10,
		$11,$12,$13,$14,$15
	)
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		image.ID,
		image.OriginalName,
		image.StoredName,
		image.OriginalWidth,
		image.OriginalHeight,
		image.ResizedWidth,
		image.ResizedHeight,
		image.OriginalSize,
		image.ResizedSize,
		image.MimeType,
		image.OriginalPath,
		image.ResizedPath,
		image.Status,
		image.CreatedAt,
		image.UpdatedAt,
	)

	if err != nil {
		return err
	}

	return nil
}

func (r *repository) GetImageByID(ctx context.Context, id string) (*Image, error) {

	query := `
	SELECT
		id,
		original_name,
		stored_name,
		original_width,
		original_height,
		resized_width,
		resized_height,
		original_size,
		resized_size,
		mime_type,
		original_path,
		resized_path,
		status,
		created_at,
		updated_at
	FROM images
	WHERE id = $1
	`

	image := &Image{}

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&image.ID,
		&image.OriginalName,
		&image.StoredName,
		&image.OriginalWidth,
		&image.OriginalHeight,
		&image.ResizedWidth,
		&image.ResizedHeight,
		&image.OriginalSize,
		&image.ResizedSize,
		&image.MimeType,
		&image.OriginalPath,
		&image.ResizedPath,
		&image.Status,
		&image.CreatedAt,
		&image.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return image, nil
}
