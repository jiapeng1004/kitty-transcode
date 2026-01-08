package file

import (
	"fmt"
	"gin-statistic/internal/config"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Localizer 负责将输入源本地化
// 如果是 URL，则下载到临时目录
// 如果是相对路径，则拼接到共享存储根目录
// 返回本地文件的绝对路径
type Localizer interface {
	Localize(source, sourceType string) (string, error)
}

type LocalizerImpl struct {
	SharedRootDir string
	TempDir       string
}

// NewLocalizer 创建本地化实现
func NewLocalizer(cfg *config.Config) *LocalizerImpl {
	return &LocalizerImpl{
		SharedRootDir: cfg.SharedRootDir,
		TempDir:       cfg.TempDir,
	}
}

// Localize 实现本地化逻辑
func (l *LocalizerImpl) Localize(source, sourceType string) (string, error) {
	if sourceType == "RELATIVE_PATH" {
		// 共享存储相对路径，直接拼接
		return filepath.Join(l.SharedRootDir, source), nil
	}

	// 简单按 URL 处理
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		return l.downloadToTemp(source)
	}

	return "", fmt.Errorf("unsupported source type: %s", sourceType)
}

func (l *LocalizerImpl) downloadToTemp(url string) (string, error) {
	if err := os.MkdirAll(l.TempDir, 0o755); err != nil {
		return "", err
	}

	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download failed, status: %s", resp.Status)
	}

	fileName := filepath.Base(resp.Request.URL.Path)
	if fileName == "" || fileName == "/" || fileName == "." {
		fileName = "downloaded"
	}

	localPath := filepath.Join(l.TempDir, fileName)
	f, err := os.Create(localPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	if _, err := io.Copy(f, resp.Body); err != nil {
		return "", err
	}

	return localPath, nil
}
