package click

//go:generate mockgen -source=click_application_service.go -destination=mock/click_application_service_mock.go -package=mock

import (
	"gin-statistic/dto"
	"gin-statistic/entity/service"
)

// ClickService 定义点击应用服务接口
type ClickService interface {
	// CreateClick 创建点击记录
	CreateClick(req *dto.ClickRequestDTO) (*dto.ClickResponseDTO, error)
	// GetClickByID 根据ID获取点击记录
	GetClickByID(id string) (*dto.ClickResponseDTO, error)
	// GetAllClicks 获取所有点击记录
	GetAllClicks() ([]*dto.ClickResponseDTO, error)
	// GetClickCount 获取点击总数
	GetClickCount() (*dto.ClickCountResponseDTO, error)
}

// ClickServiceImpl 是 ClickService 的实现
type ClickServiceImpl struct {
	clickDomainService service.ClickService
}

// NewClickService 创建一个新的 ClickService 实例
func NewClickService(clickDomainService service.ClickService) *ClickServiceImpl {
	return &ClickServiceImpl{
		clickDomainService: clickDomainService,
	}
}

// CreateClick 创建点击记录
func (s *ClickServiceImpl) CreateClick(req *dto.ClickRequestDTO) (*dto.ClickResponseDTO, error) {
	// 调用领域服务记录点击
	click, err := s.clickDomainService.RecordClick(
		req.URL,
		req.IP,
		req.UserAgent,
		req.Referer,
	)
	if err != nil {
		return nil, err
	}

	// 转换为响应DTO
	return &dto.ClickResponseDTO{
		ID:        click.ID,
		URL:       click.URL,
		IP:        click.IP.String(),
		UserAgent: click.UserAgent.String(),
		Referer:   click.Referer,
		CreatedAt: click.CreatedAt,
	}, nil
}

// GetClickByID 根据ID获取点击记录
func (s *ClickServiceImpl) GetClickByID(id string) (*dto.ClickResponseDTO, error) {
	click, err := s.clickDomainService.GetClickByID(id)
	if err != nil {
		return nil, err
	}

	return &dto.ClickResponseDTO{
		ID:        click.ID,
		URL:       click.URL,
		IP:        click.IP.String(),
		UserAgent: click.UserAgent.String(),
		Referer:   click.Referer,
		CreatedAt: click.CreatedAt,
	}, nil
}

// GetAllClicks 获取所有点击记录
func (s *ClickServiceImpl) GetAllClicks() ([]*dto.ClickResponseDTO, error) {
	clicks, err := s.clickDomainService.GetAllClicks()
	if err != nil {
		return nil, err
	}

	// 转换为响应DTO列表
	response := make([]*dto.ClickResponseDTO, len(clicks))
	for i, click := range clicks {
		response[i] = &dto.ClickResponseDTO{
			ID:        click.ID,
			URL:       click.URL,
			IP:        click.IP.String(),
			UserAgent: click.UserAgent.String(),
			Referer:   click.Referer,
			CreatedAt: click.CreatedAt,
		}
	}

	return response, nil
}

// GetClickCount 获取点击总数
func (s *ClickServiceImpl) GetClickCount() (*dto.ClickCountResponseDTO, error) {
	count, err := s.clickDomainService.GetClickCount()
	if err != nil {
		return nil, err
	}

	return &dto.ClickCountResponseDTO{Count: count}, nil
}
