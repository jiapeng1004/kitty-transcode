package service

import (
	"errors"

	"gin-statistic/internal/domain/entity"
)

// TranscodeDomainService 定义与转码任务相关的领域规则
// 目前主要负责任务状态流转校验
type TranscodeDomainService interface {
	CanStart(task *entity.TranscodeTask) error
}

type TranscodeDomainServiceImpl struct{}

// NewTranscodeDomainService 创建领域服务实例
func NewTranscodeDomainService() *TranscodeDomainServiceImpl {
	return &TranscodeDomainServiceImpl{}
}

// CanStart 校验任务是否可以开始执行
func (s *TranscodeDomainServiceImpl) CanStart(task *entity.TranscodeTask) error {
	switch task.Status {
	case entity.TaskStatusPending:
		return nil
	case entity.TaskStatusRunning:
		return errors.New("transcode task is already running")
	case entity.TaskStatusSuccess:
		return errors.New("transcode task has already succeeded")
	case entity.TaskStatusFailed:
		return errors.New("transcode task has already failed")
	case entity.TaskStatusCanceled:
		return errors.New("transcode task has been canceled")
	default:
		return errors.New("unknown transcode task status")
	}
}
