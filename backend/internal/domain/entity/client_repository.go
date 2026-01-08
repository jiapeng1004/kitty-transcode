package entity

// ClientRepository 定义客户端（AK/SK 持有者）的仓库接口
type ClientRepository interface {
	// Create 创建客户端
	Create(client *Client) error
	// FindByID 根据ID查找客户端
	FindByID(id string) (*Client, error)
	// FindByAK 根据 AK 查找客户端
	FindByAK(ak string) (*Client, error)
	// FindAll 查找所有客户端
	FindAll() ([]*Client, error)
	// Delete 删除客户端
	Delete(id string) error
}
