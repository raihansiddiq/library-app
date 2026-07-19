package utils

import (
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

func SaveBookCover(file *multipart.FileHeader) (string, error) {

	ext := strings.ToLower(filepath.Ext(file.Filename))

	allowed := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".webp": true,
	}

	if !allowed[ext] {
		return "", fmt.Errorf("format gambar tidak didukung")
	}

	if file.Size > 2*1024*1024 {
		return "", fmt.Errorf("ukuran maksimal 2MB")
	}

	filename := uuid.New().String() + ext

	dst := filepath.Join("uploads", "books", filename)

	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return "", err
	}

	return filename, nil
}
