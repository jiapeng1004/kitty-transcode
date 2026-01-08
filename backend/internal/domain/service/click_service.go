package service

//go:generate mockgen -source=click_service.go -destination=mock/click_service_mock.go -package=mock

import (
	entity2 "gin-statistic/internal/domain/entity"
	valueobject2 "gin-statistic/internal/domain/valueobject"
)

// ClickService 定义点击领域服务接口
type ClickService interface {
	// RecordClick 记录一次点击
	RecordClick(url string, ip string, userAgent string, referer string) (*entity2.Click, error)
	// GetClickByID 根据ID获取点击记录
	GetClickByID(id string) (*entity2.Click, error)
	// GetAllClicks 获取所有点击记录
	GetAllClicks() ([]*entity2.Click, error)
	// GetClickCount 获取点击总数
	GetClickCount() (int64, error)
}

// ClickServiceImpl 是 ClickService 的实现
type ClickServiceImpl struct {
	clickRepo entity2.ClickRepository
}

// NewClickService 创建一个新的 ClickService 实例
func NewClickService(clickRepo entity2.ClickRepository) *ClickServiceImpl {
	return &ClickServiceImpl{
		clickRepo: clickRepo,
	}
}

// RecordClick 记录一次点击
func (s *ClickServiceImpl) RecordClick(url string, ip string, userAgent string, referer string) (*entity2.Click, error) {
	// 验证并创建IP地址值对象
	ipAddr, err := valueobject2.NewIPAddress(ip)
	if err != nil {
		return nil, err
	}

	// 创建用户代理值对象
	ua := valueobject2.NewUserAgent(userAgent)

	// 创建点击实体
	click := entity2.NewClick(url, ipAddr, ua, referer)

	// 保存到仓库
	err = s.clickRepo.Create(click)
	if err != nil {
		return nil, err
	}

	return click, nil
}

// GetClickByID 根据ID获取点击记录
func (s *ClickServiceImpl) GetClickByID(id string) (*entity2.Click, error) {
	return s.clickRepo.FindByID(id)
}

// GetAllClicks 获取所有点击记录
func (s *ClickServiceImpl) GetAllClicks() ([]*entity2.Click, error) {
	return s.clickRepo.FindAll()
}

// GetClickCount 获取点击总数
func (s *ClickServiceImpl) GetClickCount() (int64, error) {
	return s.clickRepo.Count()
}
