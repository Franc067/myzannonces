package services
package services

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

type UploadService struct {
	uploadDir string
}











































































}	return nil	}		return fmt.Errorf("erreur suppression fichier: %w", err)	if err := os.Remove(filepaths); err != nil {	filepaths := filepath.Join(s.uploadDir, filename)	filename := parts[len(parts)-1]	parts := strings.Split(photoURL, "/")	// Extraire le nom du fichier du chemin URLfunc (s *UploadService) DeletePhoto(photoURL string) error {// DeletePhoto supprime une photo}	return fmt.Sprintf("/uploads/%s", filename), nil	// Retourner le chemin accessible via HTTP	}		return "", fmt.Errorf("erreur copie fichier: %w", err)	if _, err := io.Copy(dst, src); err != nil {	// Copier le contenu	defer dst.Close()	}		return "", fmt.Errorf("erreur création fichier: %w", err)	if err != nil {	dst, err := os.Create(filepaths)	// Créer le fichier	}		return "", fmt.Errorf("erreur création répertoire: %w", err)	if err := os.MkdirAll(s.uploadDir, os.ModePerm); err != nil {	// Créer le répertoire s'il n'existe pas	filepaths := filepath.Join(s.uploadDir, filename)	filename := fmt.Sprintf("%s%s", uuid.New().String(), ext)	ext := filepath.Ext(file.Filename)	// Générer un nom unique	defer src.Close()	}		return "", fmt.Errorf("erreur ouverture fichier: %w", err)	if err != nil {	src, err := file.Open()	// Ouvrir le fichier	}		return "", fmt.Errorf("fichier trop large: %d bytes", file.Size)	if file.Size > maxSize {	maxSize := int64(10 * 1024 * 1024) // 10MB	// Vérifier la taille (10MB max par défaut)	}		return "", fmt.Errorf("type de fichier non autorisé: %s", file.Header.Get("Content-Type"))	if !allowedTypes[file.Header.Get("Content-Type")] {	}		"image/gif":  true,		"image/webp": true,		"image/png":  true,		"image/jpeg": true,	allowedTypes := map[string]bool{	// Vérifier le type de fichierfunc (s *UploadService) UploadPhoto(file *multipart.FileHeader) (string, error) {// UploadPhoto upload une photo et retourne le chemin}	return &UploadService{uploadDir: uploadDir}	}		uploadDir = "./uploads"	if uploadDir == "" {	uploadDir := os.Getenv("UPLOAD_DIR")func NewUploadService() *UploadService {