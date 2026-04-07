package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	maxPostMediaFiles    = 10
	maxPostMediaFileSize = 20 * 1024 * 1024 // 20 MB per file
	minImageWidth        = 320
	minImageHeight       = 320
	maxImageWidth        = 4096
	maxImageHeight       = 4096
)

var (
	allowedImageExt = map[string]struct{}{".jpg": {}, ".jpeg": {}, ".png": {}, ".gif": {}}
	allowedVideoExt = map[string]struct{}{".mp4": {}, ".webm": {}, ".mov": {}}
)

type savedPostMedia struct {
	Path   string
	Type   string
	Width  int
	Height int
}

func collectPostUploadFiles(r *http.Request) []*multipart.FileHeader {
	if r.MultipartForm == nil {
		return nil
	}

	files := make([]*multipart.FileHeader, 0)
	seen := map[string]struct{}{}
	addUnique := func(headers []*multipart.FileHeader) {
		for _, h := range headers {
			if h == nil {
				continue
			}
			key := fmt.Sprintf("%s|%d|%s", h.Filename, h.Size, h.Header.Get("Content-Type"))
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			files = append(files, h)
		}
	}

	// Preferred keys for multi-file uploads.
	addUnique(r.MultipartForm.File["media"])
	addUnique(r.MultipartForm.File["media[]"])

	if len(files) > 0 {
		return files
	}

	// Backward compatibility with old single-image form field.
	addUnique(r.MultipartForm.File["image"])
	return files
}

func savePostMediaFiles(files []*multipart.FileHeader, userID int) ([]savedPostMedia, error) {
	if len(files) == 0 {
		return nil, nil
	}
	if len(files) > maxPostMediaFiles {
		return nil, fmt.Errorf("You can upload up to %d media files", maxPostMediaFiles)
	}

	if err := os.MkdirAll("uploads", os.ModePerm); err != nil {
		return nil, fmt.Errorf("Failed to create uploads directory")
	}

	saved := make([]savedPostMedia, 0, len(files))
	seenHashes := map[string]struct{}{}
	for idx, header := range files {
		if header.Size > maxPostMediaFileSize {
			return nil, fmt.Errorf("Each file must be %d MB or less", maxPostMediaFileSize/(1024*1024))
		}

		mediaType, width, height, err := validatePostMediaFile(header)
		if err != nil {
			return nil, err
		}

		hash, err := fileHeaderSHA256(header)
		if err != nil {
			return nil, fmt.Errorf("Failed to read uploaded file")
		}
		if _, exists := seenHashes[hash]; exists {
			continue
		}
		seenHashes[hash] = struct{}{}

		src, err := header.Open()
		if err != nil {
			return nil, fmt.Errorf("Failed to read uploaded file")
		}

		ext := strings.ToLower(filepath.Ext(header.Filename))
		if ext == "" {
			if mediaType == "video" {
				ext = ".mp4"
			} else {
				ext = ".jpg"
			}
		}
		filename := fmt.Sprintf("./uploads/post_media_%d_%d_%02d%s", userID, time.Now().UnixNano(), idx, ext)
		dst, err := os.Create(filename)
		if err != nil {
			src.Close()
			return nil, fmt.Errorf("Failed to save uploaded file")
		}
		_, copyErr := ioCopy(dst, src)
		src.Close()
		dst.Close()
		if copyErr != nil {
			return nil, fmt.Errorf("Failed to save uploaded file")
		}

		saved = append(saved, savedPostMedia{
			Path:   filename,
			Type:   mediaType,
			Width:  width,
			Height: height,
		})
	}

	return saved, nil
}

func validatePostMediaFile(header *multipart.FileHeader) (string, int, int, error) {
	f, err := header.Open()
	if err != nil {
		return "", 0, 0, fmt.Errorf("Invalid upload")
	}
	defer f.Close()

	buf := make([]byte, 512)
	n, _ := f.Read(buf)
	contentType := http.DetectContentType(buf[:n])
	ext := strings.ToLower(filepath.Ext(header.Filename))

	switch contentType {
	case "image/jpeg", "image/png", "image/gif":
		if _, ok := allowedImageExt[ext]; !ok {
			return "", 0, 0, fmt.Errorf("Unsupported image extension. Allowed: .jpg, .jpeg, .png, .gif")
		}
		f2, err := header.Open()
		if err != nil {
			return "", 0, 0, fmt.Errorf("Invalid image file")
		}
		defer f2.Close()
		cfg, _, err := image.DecodeConfig(f2)
		if err != nil {
			return "", 0, 0, fmt.Errorf("Unsupported image format")
		}
		if cfg.Width < minImageWidth || cfg.Height < minImageHeight || cfg.Width > maxImageWidth || cfg.Height > maxImageHeight {
			return "", 0, 0, fmt.Errorf("Image resolution must be between %dx%d and %dx%d", minImageWidth, minImageHeight, maxImageWidth, maxImageHeight)
		}
		return "image", cfg.Width, cfg.Height, nil
	case "video/mp4", "video/webm", "video/quicktime":
		if _, ok := allowedVideoExt[ext]; !ok {
			return "", 0, 0, fmt.Errorf("Unsupported video extension. Allowed: .mp4, .webm, .mov")
		}
		return "video", 0, 0, nil
	default:
		return "", 0, 0, fmt.Errorf("Only JPG, PNG, GIF, MP4, WEBM, and MOV files are allowed")
	}
}

func fetchPostMedia(postID int, legacyImage string) ([]map[string]interface{}, string) {
	rows, err := db.Query(`SELECT path, media_type, width, height FROM post_media WHERE post_id = ? ORDER BY sort_order ASC, id ASC`, postID)
	if err != nil {
		if legacyImage == "" {
			return []map[string]interface{}{}, ""
		}
		return []map[string]interface{}{{
			"url":  legacyImage,
			"type": "image",
		}}, legacyImage
	}
	defer rows.Close()

	media := make([]map[string]interface{}, 0)
	primaryImage := ""
	for rows.Next() {
		var path, mediaType string
		var width, height int
		if scanErr := rows.Scan(&path, &mediaType, &width, &height); scanErr != nil {
			continue
		}
		entry := map[string]interface{}{
			"url":  path,
			"type": mediaType,
		}
		if width > 0 {
			entry["width"] = width
		}
		if height > 0 {
			entry["height"] = height
		}
		media = append(media, entry)
		if primaryImage == "" && mediaType == "image" {
			primaryImage = path
		}
	}

	if len(media) == 0 && legacyImage != "" {
		return []map[string]interface{}{{
			"url":  legacyImage,
			"type": "image",
		}}, legacyImage
	}
	if primaryImage == "" && len(media) > 0 {
		if url, ok := media[0]["url"].(string); ok {
			primaryImage = url
		}
	}
	return media, primaryImage
}

// ioCopy is a tiny wrapper so we can keep helper logic in one file without pulling in extra symbols.
func ioCopy(dst *os.File, src multipart.File) (int64, error) {
	return dst.ReadFrom(src)
}

func fileHeaderSHA256(header *multipart.FileHeader) (string, error) {
	f, err := header.Open()
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
