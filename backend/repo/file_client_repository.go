package repo

import (
	"context"
	"encoding/json"
	"fmt"
	"gin-statistic/entity/entity"
	"gin-statistic/infra"
	"os"
	"path/filepath"
)

// FileClientRepository 基于本地文件的客户端仓储实现
// 每个客户端对应一个 JSON 文件，文件名为 {id}.json
// AK 索引通过遍历所有文件实现（MVP 简化版本）
type FileClientRepository struct {
	rootDir string
}

// NewFileClientRepository 创建文件仓储实现
func NewFileClientRepository(cfg *infra.Config) *FileClientRepository {
	rootDir := cfg.ClientFileRoot
	// 确保目录存在
	_ = os.MkdirAll(rootDir, 0o755)
	return &FileClientRepository{rootDir: rootDir}
}

func (r *FileClientRepository) clientFilePath(id string) string {
	return filepath.Join(r.rootDir, id+".json")
}

// Create 创建新客户端
func (r *FileClientRepository) Create(_ context.Context, client *entity.Client) error {
	path := r.clientFilePath(client.Id)
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("client already exists: %s", client.Id)
	}
	return r.writeClient(path, client)
}

// FindByID 根据ID读取客户端
func (r *FileClientRepository) FindByID(_ context.Context, id string) (*entity.Client, error) {
	path := r.clientFilePath(id)
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("client not found: %s", id)
		}
		return nil, err
	}
	defer f.Close()

	var client entity.Client
	if err := json.NewDecoder(f).Decode(&client); err != nil {
		return nil, err
	}
	return &client, nil
}

// FindByAK 根据 AK 查找客户端（遍历所有文件）
func (r *FileClientRepository) FindByAK(_ context.Context, ak string) (*entity.Client, error) {
	entries, err := os.ReadDir(r.rootDir)
	if err != nil {
		return nil, err
	}

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		path := filepath.Join(r.rootDir, entry.Name())
		f, err := os.Open(path)
		if err != nil {
			continue
		}

		var client entity.Client
		if err := json.NewDecoder(f).Decode(&client); err != nil {
			f.Close()
			continue
		}
		f.Close()

		if client.Ak == ak {
			return &client, nil
		}
	}

	return nil, fmt.Errorf("client not found with ak: %s", ak)
}

// FindAll 查找所有客户端
func (r *FileClientRepository) FindAll(_ context.Context) ([]*entity.Client, error) {
	entries, err := os.ReadDir(r.rootDir)
	if err != nil {
		return nil, err
	}

	var clients []*entity.Client
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		path := filepath.Join(r.rootDir, entry.Name())
		f, err := os.Open(path)
		if err != nil {
			continue
		}

		var client entity.Client
		if err := json.NewDecoder(f).Decode(&client); err != nil {
			f.Close()
			continue
		}
		f.Close()

		clients = append(clients, &client)
	}

	return clients, nil
}

// Delete 删除客户端
func (r *FileClientRepository) Delete(_ context.Context, id string) error {
	path := r.clientFilePath(id)
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("client not found: %s", id)
		}
		return err
	}
	return os.Remove(path)
}

func (r *FileClientRepository) writeClient(path string, client *entity.Client) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(client)
}
