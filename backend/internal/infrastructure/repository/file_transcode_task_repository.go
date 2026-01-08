package repository

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"gin-statistic/internal/config"
	"gin-statistic/internal/domain/entity"
)

// FileTranscodeTaskRepository 基于本地文件的转码任务仓储实现
// 每个任务对应一个 JSON 文件，文件名为 {id}.json
// 适合作为轻量级存储或开发环境使用
type FileTranscodeTaskRepository struct {
	rootDir string
}

// NewFileTranscodeTaskRepository 创建文件仓储实现
func NewFileTranscodeTaskRepository(cfg *config.Config) *FileTranscodeTaskRepository {
	rootDir := cfg.TranscodeFileRoot
	// 确保目录存在
	_ = os.MkdirAll(rootDir, 0o755)
	return &FileTranscodeTaskRepository{rootDir: rootDir}
}

func (r *FileTranscodeTaskRepository) taskFilePath(id string) string {
	return filepath.Join(r.rootDir, id+".json")
}

// Save 创建新任务
func (r *FileTranscodeTaskRepository) Save(task *entity.TranscodeTask) error {
	path := r.taskFilePath(task.ID)
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("transcode task already exists: %s", task.ID)
	}
	return r.writeTask(path, task)
}

// FindByID 根据ID读取任务
func (r *FileTranscodeTaskRepository) FindByID(id string) (*entity.TranscodeTask, error) {
	path := r.taskFilePath(id)
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("transcode task not found: %s", id)
		}
		return nil, err
	}
	defer f.Close()

	var task entity.TranscodeTask
	if err := json.NewDecoder(f).Decode(&task); err != nil {
		return nil, err
	}
	return &task, nil
}

// Update 更新任务
func (r *FileTranscodeTaskRepository) Update(task *entity.TranscodeTask) error {
	path := r.taskFilePath(task.ID)
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("transcode task not found: %s", task.ID)
		}
	}
	return r.writeTask(path, task)
}

func (r *FileTranscodeTaskRepository) writeTask(path string, task *entity.TranscodeTask) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(task)
}

// FindAll 查找所有任务
func (r *FileTranscodeTaskRepository) FindAll() ([]*entity.TranscodeTask, error) {
	entries, err := os.ReadDir(r.rootDir)
	if err != nil {
		return nil, err
	}

	var tasks []*entity.TranscodeTask
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		path := filepath.Join(r.rootDir, entry.Name())
		f, err := os.Open(path)
		if err != nil {
			continue
		}

		var task entity.TranscodeTask
		if err := json.NewDecoder(f).Decode(&task); err != nil {
			f.Close()
			continue
		}
		f.Close()

		tasks = append(tasks, &task)
	}

	return tasks, nil
}

// Delete 删除任务
func (r *FileTranscodeTaskRepository) Delete(id string) error {
	path := r.taskFilePath(id)
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("transcode task not found: %s", id)
		}
		return err
	}
	return os.Remove(path)
}
