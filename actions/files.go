package actions

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"go.laravel.com/storage"
	"go.laravel.com/web"
)

const (
	maxThumbnailBytes   = 2 << 20
	maxLessonImageBytes = 5 << 20
	maxLessonPDFBytes   = 20 << 20
)

var (
	ErrImageInvalid        = errors.New("gambar harus berformat JPG, PNG, atau WebP")
	ErrImageTooLarge       = errors.New("ukuran gambar melebihi batas maksimal")
	ErrLessonPDFInvalid    = errors.New("lampiran slide/dokumen harus berformat PDF (.pdf)")
	ErrLessonPDFTooLarge   = errors.New("ukuran file PDF maksimal 20 MB dan tidak boleh kosong")
	ErrLessonImageInvalid  = errors.New("gambar ilustrasi harus berformat JPG, PNG, WebP, atau GIF")
	ErrLessonImageTooLarge = errors.New("ukuran gambar ilustrasi maksimal 5 MB")
)

func StoreShowcaseThumbnail(ctx context.Context, upload *web.Upload) (string, error) {
	if upload == nil {
		return "", nil
	}
	if upload.Size <= 0 || upload.Size > maxThumbnailBytes {
		return "", ErrImageTooLarge
	}

	rc, err := upload.Open()
	if err != nil {
		return "", fmt.Errorf("open thumbnail: %w", err)
	}
	header := make([]byte, 512)
	n, _ := io.ReadFull(rc, header)
	_ = rc.Close()

	mime := http.DetectContentType(header[:n])
	if mime != "image/jpeg" && mime != "image/png" && mime != "image/webp" {
		return "", ErrImageInvalid
	}

	path, err := upload.Store(ctx, storage.From(ctx), "showcases")
	if err != nil {
		return "", fmt.Errorf("store thumbnail: %w", err)
	}
	return path, nil
}

func StoreLessonPDF(ctx context.Context, upload *web.Upload) (string, error) {
	if upload == nil || upload.Size <= 0 || upload.Size > maxLessonPDFBytes {
		return "", ErrLessonPDFTooLarge
	}
	rc, err := upload.Open()
	if err != nil {
		return "", fmt.Errorf("open lesson pdf: %w", err)
	}
	header := make([]byte, 512)
	n, _ := io.ReadFull(rc, header)
	_ = rc.Close()

	mime := http.DetectContentType(header[:n])
	if mime != "application/pdf" && !strings.HasPrefix(string(header[:n]), "%PDF-") {
		return "", ErrLessonPDFInvalid
	}

	path, err := upload.Store(ctx, storage.From(ctx), "lesson-attachments")
	if err != nil {
		return "", fmt.Errorf("store lesson pdf: %w", err)
	}
	return path, nil
}

func StoreLessonImage(ctx context.Context, upload *web.Upload) (string, error) {
	if upload == nil || upload.Size <= 0 || upload.Size > maxLessonImageBytes {
		return "", ErrLessonImageTooLarge
	}
	rc, err := upload.Open()
	if err != nil {
		return "", fmt.Errorf("open lesson image: %w", err)
	}
	header := make([]byte, 512)
	n, _ := io.ReadFull(rc, header)
	_ = rc.Close()

	mime := http.DetectContentType(header[:n])
	switch mime {
	case "image/jpeg", "image/png", "image/webp", "image/gif":
	default:
		return "", ErrLessonImageInvalid
	}

	path, err := upload.Store(ctx, storage.From(ctx), "lesson-images")
	if err != nil {
		return "", fmt.Errorf("store lesson image: %w", err)
	}
	return path, nil
}

func DeleteStoredFile(ctx context.Context, path *string) {
	if path == nil || strings.TrimSpace(*path) == "" {
		return
	}
	_ = storage.Delete(ctx, *path)
}
