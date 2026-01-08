package entity

//go:generate mockgen -source=click_repository.go -destination=mock/click_repository_mock.go -package=mock

// ClickRepository 定义点击实体的仓库接口
type ClickRepository interface {
	// Create 创建一条点击记录
	Create(click *Click) error
	// FindByID 根据ID查找点击记录
	FindByID(id string) (*Click, error)
	// FindAll 查找所有点击记录
	FindAll() ([]*Click, error)
	// Count 统计点击记录总数
	Count() (int64, error)
}
