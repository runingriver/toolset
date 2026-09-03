package history

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
)

// ErrNoFavicon 表示 Chrome 没有为该页面保存可用图标。
var ErrNoFavicon = errors.New("没有可用的 favicon")

// Favicons 提供对已发布 Favicons 快照的只读访问。
type Favicons struct {
	db *sql.DB
}

// OpenFavicons 打开只读 Favicons 快照；连接策略与 History 完全相同。
func OpenFavicons(file string) (*Favicons, error) {
	db, err := openSnapshotDatabase(file)
	if err != nil {
		return nil, err
	}
	return &Favicons{db: db}, nil
}

// Close 关闭 favicon 快照连接。
func (f *Favicons) Close() error {
	return f.db.Close()
}

// CacheIcon 查找 Chrome 保存的最大图标，并按 URL 与图标内容生成稳定缓存键。
// 原子 rename 可避免 Alfred 读到只写了一部分的图片文件。
func (f *Favicons) CacheIcon(pageURL, cacheDir string) (string, error) {
	data, err := f.find(pageURL)
	if err != nil {
		return "", err
	}
	extension, err := imageExtension(data)
	if err != nil {
		return "", err
	}

	iconDir := filepath.Join(cacheDir, "favicons")
	if err := os.MkdirAll(iconDir, 0700); err != nil {
		return "", err
	}
	hash := sha256.New()
	hash.Write([]byte(pageURL))
	hash.Write([]byte{0})
	hash.Write(data)
	iconName := hex.EncodeToString(hash.Sum(nil)[:16]) + extension
	iconPath := filepath.Join(iconDir, iconName)
	if info, err := os.Stat(iconPath); err == nil && info.Mode().IsRegular() && info.Size() > 0 {
		return iconPath, nil
	}

	temporary, err := os.CreateTemp(iconDir, "favicon.tmp-")
	if err != nil {
		return "", err
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if err := temporary.Chmod(0600); err != nil {
		temporary.Close()
		return "", err
	}
	if _, err := temporary.Write(data); err != nil {
		temporary.Close()
		return "", err
	}
	if err := temporary.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(temporaryPath, iconPath); err != nil {
		return "", err
	}
	return iconPath, nil
}

func (f *Favicons) find(pageURL string) ([]byte, error) {
	const statement = `
		SELECT favicon_bitmaps.image_data
		FROM icon_mapping
		JOIN favicon_bitmaps ON favicon_bitmaps.icon_id = icon_mapping.icon_id
		WHERE icon_mapping.page_url = ?
		  AND length(favicon_bitmaps.image_data) > 0
		ORDER BY favicon_bitmaps.width DESC, favicon_bitmaps.last_updated DESC
		LIMIT 1
	`

	var data []byte
	if err := f.db.QueryRow(statement, pageURL).Scan(&data); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNoFavicon
		}
		return nil, err
	}
	if len(data) == 0 {
		return nil, ErrNoFavicon
	}
	return data, nil
}

func imageExtension(data []byte) (string, error) {
	switch http.DetectContentType(data) {
	case "image/png":
		return ".png", nil
	case "image/jpeg":
		return ".jpg", nil
	case "image/gif":
		return ".gif", nil
	case "image/x-icon", "image/vnd.microsoft.icon":
		return ".ico", nil
	default:
		return "", fmt.Errorf("不支持的 favicon 格式")
	}
}
