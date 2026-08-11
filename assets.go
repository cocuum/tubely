package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (cfg apiConfig) ensureAssetsDir() error {
	if _, err := os.Stat(cfg.assetsRoot); os.IsNotExist(err) {
		return os.Mkdir(cfg.assetsRoot, 0755)
	}
	return nil
}

func getAssetKey(mediaType string) string {
	key := make([]byte, 32)
	rand.Read(key)
	mediaID := base64.RawURLEncoding.EncodeToString(key)
	ext := mediaTypeToExt(mediaType)
	return fmt.Sprintf("%s%s", mediaID, ext)
}

func (cfg apiConfig) getAssetDiskPath(assetPath string) string {
	return filepath.Join(cfg.assetsRoot, assetPath)
}

func (cfg apiConfig) getAssetURL(assetKey string) string {
	return fmt.Sprintf("http://localhost:%s/assets/%s", cfg.port, assetKey)
}

func (cfg apiConfig) getObjectURL(assetKey string) string {
	return fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", cfg.s3Bucket,cfg.s3Region,assetKey)
}

func mediaTypeToExt(mediaType string) string {
	parts := strings.Split(mediaType, "/")
	if len(parts) != 2 {
		return ".bin"
	}
	return "." + parts[1]
}