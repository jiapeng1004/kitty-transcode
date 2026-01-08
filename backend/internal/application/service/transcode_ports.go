package service

import (
	"gin-statistic/internal/domain/entity"
)

// SourceLocalizer 抽象输入源本地化能力（URL 下载、本地路径拼接等）
type SourceLocalizer interface {
	Localize(source, sourceType string) (string, error)
}

// MediaInfo 表示音视频元信息
type MediaInfo struct {
	Duration   float64
	VideoCodec string
	AudioCodec string
	Width      int
	Height     int
	Bitrate    int64
}

// TranscodeExecutor 抽象转码执行能力（例如通过 FFmpeg 等实现）
type TranscodeExecutor interface {
	TranscodeWithProgress(task *entity.TranscodeTask, inputPath string, cb func(progress float64)) (outputRelPath, outputURL string, err error)

	// GetMediaInfo 获取指定媒体文件的元信息
	GetMediaInfo(inputPath string) (*MediaInfo, error)
}

// TaskNotifier 抽象任务进度/结果通知能力（例如 HTTP 回调等）
type TaskNotifier interface {
	NotifyProgress(task *entity.TranscodeTask) error
	NotifyResult(task *entity.TranscodeTask) error
}
