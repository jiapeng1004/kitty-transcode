package ffmpeg

import (
	"bufio"
	"bytes"
	"fmt"
	"gin-statistic/internal/application/service"
	"gin-statistic/internal/config"
	"gin-statistic/internal/domain/entity"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Executor 定义FFmpeg执行器接口
type Executor interface {
	// TranscodeWithProgress 执行转码并通过回调报告进度，返回输出相对路径和HTTP URL
	TranscodeWithProgress(task *entity.TranscodeTask, inputPath string, cb func(progress float64)) (outputRelPath, outputURL string, err error)

	// GetMediaInfo 获取媒体元信息
	GetMediaInfo(inputPath string) (*service.MediaInfo, error)
}

// ExecutorImpl FFmpeg 执行器实现
// 通过 FFmpegPath 指定 ffmpeg 可执行文件路径
// OutputRootDir 为输出文件根目录
// OutputBaseURL 为输出文件的 HTTP 访问前缀
//
// 进度计算基于 ffprobe 获取的总时长与 ffmpeg stderr 中的 time= 字段
type ExecutorImpl struct {
	FFmpegPath    string
	FFprobePath   string
	OutputRootDir string
	OutputBaseURL string
}

// NewExecutor 创建执行器实例
func NewExecutor(cfg *config.Config) *ExecutorImpl {
	return &ExecutorImpl{
		FFmpegPath:    cfg.FFmpegPath,
		FFprobePath:   "", // 默认与 ffmpeg 同目录
		OutputRootDir: cfg.FFmpegOutputRoot,
		OutputBaseURL: strings.TrimRight(cfg.FFmpegOutputBaseURL, "/"),
	}
}

var timeRegex = regexp.MustCompile(`time=(\d+):(\d+):(\d+)\.(\d+)`)

// GetMediaInfo 获取媒体元信息（当前仅返回时长，可按需扩展）
func (e *ExecutorImpl) GetMediaInfo(inputPath string) (*service.MediaInfo, error) {
	duration, err := e.probeDuration(inputPath)
	if err != nil {
		return nil, err
	}
	return &service.MediaInfo{Duration: duration}, nil
}

// TranscodeWithProgress 执行转码
func (e *ExecutorImpl) TranscodeWithProgress(task *entity.TranscodeTask, inputPath string, cb func(progress float64)) (string, string, error) {
	// 根据任务ID与预设构造输出文件名，这里先简单使用 mp4
	fileName := task.ID + ".mp4"
	outputRel := fileName
	outputPath := filepath.Join(e.OutputRootDir, fileName)

	// 确保输出目录存在
	if err := os.MkdirAll(e.OutputRootDir, 0o755); err != nil {
		return "", "", err
	}

	// 获取总时长
	durationSec, err := e.probeDuration(inputPath)
	if err != nil {
		return "", "", err
	}

	args := []string{
		"-y",
		"-i", inputPath,
		"-c:v", "libx264",
		"-preset", "veryfast",
		"-c:a", "aac",
	}

	// 可选：根据任务参数设置分辨率和码率
	if task.VideoWidth > 0 && task.VideoHeight > 0 {
		args = append(args, "-s", fmt.Sprintf("%dx%d", task.VideoWidth, task.VideoHeight))
	}
	if task.VideoBitrate != "" {
		args = append(args, "-b:v", task.VideoBitrate)
	}
	if task.AudioBitrate != "" {
		args = append(args, "-b:a", task.AudioBitrate)
	}

	args = append(args, outputPath)

	cmd := exec.Command(e.FFmpegPath, args...)
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return "", "", err
	}

	if err := cmd.Start(); err != nil {
		return "", "", err
	}

	scanner := bufio.NewScanner(stderrPipe)
	for scanner.Scan() {
		line := scanner.Text()
		if m := timeRegex.FindStringSubmatch(line); len(m) == 5 {
			progress := calcProgress(m, durationSec)
			if cb != nil {
				cb(progress)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return "", "", err
	}

	if err := cmd.Wait(); err != nil {
		return "", "", err
	}

	outputURL := ""
	if e.OutputBaseURL != "" {
		outputURL = e.OutputBaseURL + "/" + outputRel
	}

	return outputRel, outputURL, nil
}

// probeDuration 使用 ffprobe 获取媒体总时长（秒）
func (e *ExecutorImpl) probeDuration(inputPath string) (float64, error) {
	ffprobe := e.FFprobePath
	if ffprobe == "" {
		// 如果未显式指定，则默认与 FFmpegPath 同目录下的 ffprobe
		ffprobe = "ffprobe"
	}

	args := []string{
		"-v", "error",
		"-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1",
		inputPath,
	}

	cmd := exec.Command(ffprobe, args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return 0, fmt.Errorf("ffprobe failed: %w", err)
	}

	text := strings.TrimSpace(out.String())
	if text == "" {
		return 0, fmt.Errorf("ffprobe returned empty duration")
	}

	sec, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, fmt.Errorf("parse duration failed: %w", err)
	}
	if sec <= 0 {
		return 0, fmt.Errorf("invalid duration: %f", sec)
	}
	return sec, nil
}

func calcProgress(matches []string, durationSec float64) float64 {
	if len(matches) != 5 || durationSec <= 0 {
		return 0
	}

	h, _ := strconv.Atoi(matches[1])
	m, _ := strconv.Atoi(matches[2])
	s, _ := strconv.Atoi(matches[3])

	curSec := float64(h*3600 + m*60 + s)
	progress := curSec / durationSec * 100
	if progress < 0 {
		progress = 0
	}
	if progress > 100 {
		progress = 100
	}
	return progress
}
