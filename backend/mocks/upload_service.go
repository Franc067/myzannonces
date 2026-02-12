package mocks
package mocks

import (
	"fmt"
	"mime/multipart"
)

// MockUploadService fournit l'upload de fichiers en mémoire
type MockUploadService struct {
}

func NewMockUploadService() *MockUploadService {
	return &MockUploadService{}
}

func (s *MockUploadService) UploadPhoto(file *multipart.FileHeader) (string, error) {
	// Vérifier le type de fichier
	allowedTypes := map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
		"image/webp": true,
		"image/gif":  true,
	}

	if !allowedTypes[file.Header.Get("Content-Type")] {
		return "", fmt.Errorf("type de fichier non autorisé")
	}

	// Retourner une URL fictive
	return fmt.Sprintf("/uploads/mock-%s", file.Filename), nil
}

func (s *MockUploadService) DeletePhoto(photoURL string) error {
	return nil
}
