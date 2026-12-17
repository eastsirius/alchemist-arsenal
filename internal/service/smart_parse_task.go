package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
	"gitee.com/eastsirius/alchemist-arsenal/internal/imageicon"
	"gitee.com/eastsirius/alchemist-arsenal/internal/model"
)

const (
	SmartTaskStatusPending   = "pending"
	SmartTaskStatusRunning   = "running"
	SmartTaskStatusSucceeded = "succeeded"
	SmartTaskStatusFailed    = "failed"
	SmartTaskStatusCancelled = "cancelled"

	SmartTaskStagePreparing  = "preparing"
	SmartTaskStageSlicing    = "slicing"
	SmartTaskStageExtracting = "extracting"
	SmartTaskStageMerging    = "merging"
	SmartTaskStageDone       = "done"

	maxSmartPartialName       = 256
	maxSmartPartialDesc       = 300
	maxSmartPartialDetail     = 1500
	maxSmartPartialWarnings   = 5
	maxSmartPartialCandidates = 8
)

// SmartItemClassTaskImage 是任务接口上传的临时图片文件。
type SmartItemClassTaskImage struct {
	Filename string
	Path     string
}

// SmartItemClassTaskInput 是创建智能解析任务的输入。
type SmartItemClassTaskInput struct {
	Text      string
	UploadDir string
	Images    []SmartItemClassTaskImage
}

// SmartItemClassTaskProgress 是任务进度。
type SmartItemClassTaskProgress struct {
	TotalFrames      int `json:"total_frames"`
	ProcessedFrames  int `json:"processed_frames"`
	TotalBatches     int `json:"total_batches"`
	ProcessedBatches int `json:"processed_batches"`
}

// SmartItemClassTaskSnapshot 是任务状态快照。
type SmartItemClassTaskSnapshot struct {
	ID        string                     `json:"task_id"`
	Status    string                     `json:"status"`
	Stage     string                     `json:"stage"`
	Progress  SmartItemClassTaskProgress `json:"progress"`
	Result    *SmartItemClassParseResult `json:"result,omitempty"`
	Err       error                      `json:"-"`
	CreatedAt time.Time                  `json:"created_at"`
	UpdatedAt time.Time                  `json:"updated_at"`
}

type smartParseTaskManager struct {
	mu        sync.Mutex
	root      string
	tasks     map[string]*smartParseTask
	runSem    chan struct{}
	decodeSem chan struct{}
}

type smartParseTask struct {
	id          string
	userID      int64
	workspaceID int64
	text        string
	images      []SmartItemClassTaskImage
	dir         string

	status   string
	stage    string
	progress SmartItemClassTaskProgress
	result   *SmartItemClassParseResult
	err      error
	canceled bool

	createdAt  time.Time
	updatedAt  time.Time
	finishedAt time.Time

	ctx    context.Context
	cancel context.CancelFunc
}

func newSmartParseTaskManager(root string) *smartParseTaskManager {
	_ = os.MkdirAll(root, 0o700)
	if entries, err := os.ReadDir(root); err == nil {
		for _, entry := range entries {
			_ = os.RemoveAll(filepath.Join(root, entry.Name()))
		}
	}
	return &smartParseTaskManager{
		root:      root,
		tasks:     make(map[string]*smartParseTask),
		runSem:    make(chan struct{}, maxSmartParseRunningTasks),
		decodeSem: make(chan struct{}, 1),
	}
}

func (m *smartParseTaskManager) cleanupExpiredLocked(now time.Time) {
	for id, task := range m.tasks {
		if task.finishedAt.IsZero() {
			continue
		}
		if now.Sub(task.finishedAt) > maxSmartParseTaskTTL {
			delete(m.tasks, id)
		}
	}
}

func randomTaskID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func (m *smartParseTaskManager) snapshotLocked(task *smartParseTask) *SmartItemClassTaskSnapshot {
	return &SmartItemClassTaskSnapshot{
		ID:        task.id,
		Status:    task.status,
		Stage:     task.stage,
		Progress:  task.progress,
		Result:    task.result,
		Err:       task.err,
		CreatedAt: task.createdAt,
		UpdatedAt: task.updatedAt,
	}
}

func (m *smartParseTaskManager) snapshot(task *smartParseTask) *SmartItemClassTaskSnapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.snapshotLocked(task)
}

func (m *smartParseTaskManager) update(task *smartParseTask, fn func(task *smartParseTask)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	fn(task)
	task.updatedAt = time.Now()
}

func (m *smartParseTaskManager) markStage(task *smartParseTask, stage string) {
	m.update(task, func(task *smartParseTask) {
		task.stage = stage
	})
}

func (m *smartParseTaskManager) setProgress(task *smartParseTask, totalFrames, totalBatches int) {
	m.update(task, func(task *smartParseTask) {
		task.progress.TotalFrames = totalFrames
		task.progress.TotalBatches = totalBatches
	})
}

func (m *smartParseTaskManager) addProcessed(task *smartParseTask, batches, frames int) {
	m.update(task, func(task *smartParseTask) {
		task.progress.ProcessedBatches += batches
		task.progress.ProcessedFrames += frames
	})
}

func (m *smartParseTaskManager) isCanceled(task *smartParseTask) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return task.canceled || errors.Is(task.ctx.Err(), context.Canceled)
}

func (m *smartParseTaskManager) finishCancelled(task *smartParseTask) {
	m.update(task, func(task *smartParseTask) {
		if task.status == SmartTaskStatusSucceeded || task.status == SmartTaskStatusFailed {
			return
		}
		task.status = SmartTaskStatusCancelled
		task.stage = SmartTaskStageDone
		task.finishedAt = time.Now()
	})
}

func (m *smartParseTaskManager) finishFailed(task *smartParseTask, err error) {
	m.update(task, func(task *smartParseTask) {
		if task.canceled {
			task.status = SmartTaskStatusCancelled
			task.stage = SmartTaskStageDone
		} else {
			task.status = SmartTaskStatusFailed
			task.stage = SmartTaskStageDone
			task.err = err
		}
		task.finishedAt = time.Now()
	})
}

func (m *smartParseTaskManager) finishSucceeded(task *smartParseTask, result *SmartItemClassParseResult) {
	m.update(task, func(task *smartParseTask) {
		if task.canceled {
			task.status = SmartTaskStatusCancelled
			task.stage = SmartTaskStageDone
			task.finishedAt = time.Now()
			return
		}
		task.status = SmartTaskStatusSucceeded
		task.stage = SmartTaskStageDone
		task.result = result
		task.progress.ProcessedFrames = task.progress.TotalFrames
		task.progress.ProcessedBatches = task.progress.TotalBatches
		task.finishedAt = time.Now()
	})
}

// SubmitSmartItemClassTask 创建长截图异步解析任务。
func (s *Service) SubmitSmartItemClassTask(ctx context.Context, user *model.User, workspaceID int64, in SmartItemClassTaskInput) (*SmartItemClassTaskSnapshot, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	text := strings.TrimSpace(in.Text)
	if utf8.RuneCountInString(text) > maxSmartItemClassTextLength {
		return nil, apperr.SmartItemClassTextTooLong
	}
	if len(in.Images) > maxSmartItemClassImages {
		return nil, apperr.SmartItemClassImageTooMany
	}
	if text == "" && len(in.Images) == 0 {
		return nil, apperr.SmartItemClassInputInvalid
	}
	if len(in.Images) > 0 && strings.TrimSpace(in.UploadDir) == "" {
		return nil, apperr.InvalidRequest
	}
	setting, apiKey, err := s.activeLLMSetting(ctx)
	if err != nil {
		return nil, err
	}
	if len(in.Images) > 0 && !setting.VisionEnabled {
		return nil, apperr.LLMVisionNotSupported
	}
	id, err := randomTaskID()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	taskCtx, cancel := context.WithCancel(context.Background())
	task := &smartParseTask{
		id:          id,
		userID:      user.ID,
		workspaceID: workspaceID,
		text:        text,
		images:      append([]SmartItemClassTaskImage(nil), in.Images...),
		dir:         in.UploadDir,
		status:      SmartTaskStatusPending,
		stage:       SmartTaskStagePreparing,
		createdAt:   now,
		updatedAt:   now,
		ctx:         taskCtx,
		cancel:      cancel,
	}

	m := s.smartTasks
	m.mu.Lock()
	m.cleanupExpiredLocked(now)
	active := 0
	for _, item := range m.tasks {
		if item.userID == user.ID && (item.status == SmartTaskStatusPending || item.status == SmartTaskStatusRunning) {
			active++
		}
	}
	if active >= maxSmartParseTasksPerUser {
		m.mu.Unlock()
		cancel()
		return nil, apperr.SmartItemClassTaskTooMany
	}
	m.tasks[id] = task
	snapshot := m.snapshotLocked(task)
	m.mu.Unlock()

	go s.runSmartParseTask(task, setting, apiKey)
	return snapshot, nil
}

// SmartItemClassTaskStatus 查询任务状态。
func (s *Service) SmartItemClassTaskStatus(ctx context.Context, user *model.User, workspaceID int64, taskID string) (*SmartItemClassTaskSnapshot, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, false); err != nil {
		return nil, err
	}
	m := s.smartTasks
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cleanupExpiredLocked(time.Now())
	task, ok := m.tasks[strings.TrimSpace(taskID)]
	if !ok || task.workspaceID != workspaceID || task.userID != user.ID {
		return nil, apperr.SmartItemClassTaskNotFound
	}
	return m.snapshotLocked(task), nil
}

// CancelSmartItemClassTask 取消任务并清理其临时文件。
func (s *Service) CancelSmartItemClassTask(ctx context.Context, user *model.User, workspaceID int64, taskID string) (*SmartItemClassTaskSnapshot, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, false); err != nil {
		return nil, err
	}
	m := s.smartTasks
	m.mu.Lock()
	m.cleanupExpiredLocked(time.Now())
	task, ok := m.tasks[strings.TrimSpace(taskID)]
	if !ok || task.workspaceID != workspaceID || task.userID != user.ID {
		m.mu.Unlock()
		return nil, apperr.SmartItemClassTaskNotFound
	}
	if task.status == SmartTaskStatusPending || task.status == SmartTaskStatusRunning {
		task.canceled = true
		task.status = SmartTaskStatusCancelled
		task.stage = SmartTaskStageDone
		task.finishedAt = time.Now()
		task.updatedAt = time.Now()
		task.cancel()
	}
	snapshot := m.snapshotLocked(task)
	m.mu.Unlock()
	return snapshot, nil
}

func (s *Service) runSmartParseTask(task *smartParseTask, setting *model.LLMSetting, apiKey string) {
	m := s.smartTasks
	defer func() {
		_ = os.RemoveAll(task.dir)
		task.cancel()
	}()

	select {
	case m.runSem <- struct{}{}:
		defer func() { <-m.runSem }()
	case <-task.ctx.Done():
		m.finishCancelled(task)
		return
	}
	m.update(task, func(task *smartParseTask) {
		if task.status == SmartTaskStatusPending {
			task.status = SmartTaskStatusRunning
			task.stage = SmartTaskStagePreparing
		}
	})
	if m.isCanceled(task) {
		m.finishCancelled(task)
		return
	}

	result, err := s.executeSmartParseTask(task, setting, apiKey)
	if err != nil {
		if m.isCanceled(task) || errors.Is(err, context.Canceled) {
			m.finishCancelled(task)
			return
		}
		m.finishFailed(task, err)
		return
	}
	m.finishSucceeded(task, result)
}

func (s *Service) executeSmartParseTask(task *smartParseTask, setting *model.LLMSetting, apiKey string) (*SmartItemClassParseResult, error) {
	prepared, err := s.prepareSmartTaskFrames(task)
	if err != nil {
		return nil, err
	}
	if len(prepared) == 0 && task.text == "" {
		return nil, apperr.SmartItemClassInputInvalid
	}
	if len(prepared) > 0 && !setting.VisionEnabled {
		return nil, apperr.LLMVisionNotSupported
	}
	labelOptions, labelSet, err := s.workspaceLabelOptions(task.ctx, task.workspaceID)
	if err != nil {
		return nil, err
	}
	m := s.smartTasks
	if len(prepared) <= maxSmartBatchFrames {
		m.setProgress(task, len(prepared), 1)
		m.markStage(task, SmartTaskStageExtracting)
		result, err := s.parseSmartFramesSingle(task.ctx, setting, apiKey, labelOptions, labelSet, task.text, prepared)
		if err != nil {
			return nil, err
		}
		m.addProcessed(task, 1, len(prepared))
		return result, nil
	}
	return s.parseSmartPreparedFramesBatched(task, setting, apiKey, labelOptions, labelSet, prepared)
}

func inspectSmartTaskImage(path string) (string, image.Config, int64, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", image.Config{}, 0, apperr.SmartItemClassImageTypeInvalid
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || info.Size() <= 0 {
		return "", image.Config{}, 0, apperr.SmartItemClassImageTypeInvalid
	}
	if info.Size() > maxSmartItemClassImageBytes {
		return "", image.Config{}, info.Size(), apperr.SmartItemClassImageTooLarge
	}
	header := make([]byte, 512)
	n, _ := io.ReadFull(file, header)
	mimeType, _, ok := imageicon.Detect(header[:n])
	if !ok {
		return "", image.Config{}, info.Size(), apperr.SmartItemClassImageTypeInvalid
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", image.Config{}, info.Size(), apperr.SmartItemClassImageTypeInvalid
	}
	cfg, _, err := image.DecodeConfig(file)
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return "", image.Config{}, info.Size(), apperr.SmartItemClassImageTypeInvalid
	}
	if _, err := validateSmartImageDimensions(cfg.Width, cfg.Height, true); err != nil {
		return "", image.Config{}, info.Size(), err
	}
	return mimeType, cfg, info.Size(), nil
}

func (s *Service) prepareSmartTaskFrames(task *smartParseTask) ([]preparedSmartImage, error) {
	m := s.smartTasks
	m.markStage(task, SmartTaskStageSlicing)
	prepared := make([]preparedSmartImage, 0)
	for index, item := range task.images {
		if task.ctx.Err() != nil {
			return nil, task.ctx.Err()
		}
		mimeType, cfg, _, err := inspectSmartTaskImage(item.Path)
		if err != nil {
			return nil, err
		}
		long, err := validateSmartImageDimensions(cfg.Width, cfg.Height, true)
		if err != nil {
			return nil, err
		}
		if !long {
			data, err := os.ReadFile(item.Path)
			if err != nil {
				return nil, apperr.SmartItemClassImageTypeInvalid
			}
			if len(data) > maxSmartItemClassImageBytes {
				return nil, apperr.SmartItemClassImageTooLarge
			}
			if len(prepared)+1 > maxSmartFrames {
				return nil, apperr.SmartItemClassImageTooManyFrames
			}
			prepared = append(prepared, preparedSmartImage{Mime: mimeType, Data: data})
			continue
		}

		select {
		case m.decodeSem <- struct{}{}:
		case <-task.ctx.Done():
			return nil, task.ctx.Err()
		}
		file, err := os.Open(item.Path)
		if err != nil {
			<-m.decodeSem
			return nil, apperr.SmartItemClassImageTypeInvalid
		}
		decoded, _, decodeErr := image.Decode(file)
		_ = file.Close()
		if decodeErr != nil {
			<-m.decodeSem
			return nil, apperr.SmartItemClassImageTypeInvalid
		}
		slices, sliceErr := sliceSmartImage(decoded, index)
		decoded = nil
		<-m.decodeSem
		if sliceErr != nil {
			return nil, sliceErr
		}
		nonBlank := make([]smartSliceFrame, 0, len(slices))
		for _, frame := range slices {
			if !frame.Blank {
				nonBlank = append(nonBlank, frame)
			}
		}
		if len(nonBlank) == 0 && len(slices) > 0 {
			nonBlank = append(nonBlank, slices[0])
		}
		if len(prepared)+len(nonBlank) > maxSmartFrames {
			return nil, apperr.SmartItemClassImageTooManyFrames
		}
		for _, frame := range nonBlank {
			prepared = append(prepared, preparedSmartImage{Mime: frame.Mime, Data: frame.Data})
		}
		m.update(task, func(task *smartParseTask) {
			task.progress.TotalFrames = len(prepared)
		})
	}
	m.setProgress(task, len(prepared), 0)
	return prepared, nil
}

func buildSmartPartialSystemPrompt(labels []smartLabelOption, detailChars int) string {
	var b strings.Builder
	b.WriteString("你是一个物品管理系统的“物品信息分段提取助手”。用户上传了一张很长的物品信息截图，并已被切分成多批连续片段。")
	b.WriteString("你每次只看到其中一批片段，请只基于当前这批图片提取物品类信息线索，不要编造图片中不存在的内容。\n")
	b.WriteString("只输出一个 JSON 对象，不要输出 Markdown 代码块、解释或其他文字。\n")
	b.WriteString("JSON 字段定义：\n")
	b.WriteString("- name：本批图片中出现的物品名称线索，没有时输出空字符串；\n")
	b.WriteString("- description：本批图片中与物品简介相关的信息摘要，不超过 200 字；\n")
	fmt.Fprintf(&b, "- detail_md：本批图片中可用于物品类详情的规格参数、材质、用途、注意事项等 Markdown 片段，不超过 %d 字，没有时输出空字符串；\n", detailChars)
	b.WriteString("- unit_price：图片中出现的单价（元，数字），无法确定时输出 0；\n")
	b.WriteString("- status：状态，只能是 normal（正常）或 out_of_stock（断货），无法确定时输出 normal；\n")
	b.WriteString("- tag_ids：从下方当前工作空间标签列表中选择匹配的标签 ID 数组，没有匹配时输出 []，禁止编造 ID；\n")
	b.WriteString("- preview_candidates：本批图片中适合作为物品类预览图的主体候选，最多 3 个，每项格式为 {\"frame_index\": 本批图片序号（从 0 开始）, \"box\": [x, y, width, height]（均为 0-1 归一化数值）, \"reason\": \"简述\", \"score\": 0-1 数值}；没有合适候选时输出 []；\n")
	b.WriteString("- warnings：需要提醒用户的信息数组，没有时输出 []。\n\n")
	writeSmartLabelList(&b, labels)
	return b.String()
}

func buildSmartPartialUserText(batchIndex, totalBatches, count int) string {
	return fmt.Sprintf("以下是物品信息长截图的第 %d/%d 批，共 %d 张连续片段图片，图片序号从 0 开始，按从上到下排列，相邻批次可能首尾重叠。请提取本批图片中的信息线索。", batchIndex+1, totalBatches, count)
}

func buildSmartMergeSystemPrompt(labels []smartLabelOption, detailChars int) string {
	var b strings.Builder
	b.WriteString("你是一个物品管理系统的“物品类信息汇总助手”。你会收到用户输入文本、按从上到下的顺序从一张长截图各批次提取出的局部 JSON 结果，以及候选预览图列表。\n")
	b.WriteString("请合并所有信息，去除重复和重叠内容，解决不同批次之间的冲突，生成最终的物品类信息。\n")
	b.WriteString("只输出一个 JSON 对象，不要输出 Markdown 代码块、解释或其他文字。\n")
	b.WriteString("JSON 字段定义：\n")
	b.WriteString("- name：物品类名称，简洁清晰，保留型号、规格等关键信息；\n")
	b.WriteString("- description：物品类简介，不超过 200 字；\n")
	fmt.Fprintf(&b, "- detail_md：物品类详情 Markdown，可包含规格参数、用途、注意事项等，尽量精简且不超过 %d 字；信息不足时输出空字符串，不要编造资料中不存在的信息；\n", detailChars)
	b.WriteString("- unit_price：单价（元，数字）；无法确定时输出 0；\n")
	b.WriteString("- status：状态，只能是 normal（正常）或 out_of_stock（断货），默认 normal；\n")
	b.WriteString("- tag_ids：从下方提供的当前工作空间标签列表中选择匹配的标签 ID 数组，没有匹配时输出 []，禁止编造 ID；\n")
	b.WriteString("- preview_candidate_id：从候选预览图列表中选择最适合作为预览图的候选 ID（如 C0），没有候选或无法判断时输出空字符串；\n")
	b.WriteString("- warnings：需要提醒用户的信息数组，没有时输出 []。\n\n")
	writeSmartLabelList(&b, labels)
	return b.String()
}

type smartPartialCandidate struct {
	FrameIndex int
	Box        []float64
	Reason     string
	Score      float64
}

type smartPartialResult struct {
	Name              string
	Description       string
	DetailMD          string
	UnitPrice         float64
	UnitPriceSet      bool
	Status            string
	TagIDs            []int64
	PreviewCandidates []smartPartialCandidate
	Warnings          []string
}

type smartPartialRawCandidate struct {
	FrameIndex json.RawMessage `json:"frame_index"`
	Box        json.RawMessage `json:"box"`
	Reason     json.RawMessage `json:"reason"`
	Score      json.RawMessage `json:"score"`
}

type smartPartialRawResponse struct {
	smartRawFields
	PreviewCandidates json.RawMessage `json:"preview_candidates"`
}

type smartMergeCandidate struct {
	ID         string
	FrameIndex int
	Box        []float64
	Reason     string
	Score      float64
}

func parseSmartPartial(content string) (smartPartialResult, error) {
	return parseSmartPartialWithLimit(content, 0)
}

func parseSmartPartialWithLimit(content string, detailLimit int) (smartPartialResult, error) {
	jsonText, err := extractSmartJSONObject(content)
	if err != nil {
		return smartPartialResult{}, err
	}
	var raw smartPartialRawResponse
	if err := json.Unmarshal([]byte(jsonText), &raw); err != nil {
		return smartPartialResult{}, apperr.LLMResponseInvalid
	}
	result := smartPartialResult{
		Name:        parseJSONString(raw.Name),
		Description: parseJSONString(raw.Description),
		DetailMD:    strings.TrimSpace(parseJSONString(raw.DetailMD)),
		Status:      strings.ToLower(parseJSONString(raw.Status)),
		TagIDs:      parseJSONIntSlice(raw.TagIDs),
		Warnings:    parseJSONStringSlice(raw.Warnings),
	}
	if truncated, ok := truncateRunes(result.Name, maxSmartPartialName); ok {
		result.Name = truncated
	}
	if truncated, ok := truncateRunes(result.Description, maxSmartPartialDesc); ok {
		result.Description = truncated
	}
	limit := maxSmartPartialDetail
	if detailLimit > 0 {
		limit = detailLimit
	}
	if truncated, ok := truncateRunes(result.DetailMD, limit); ok {
		result.DetailMD = truncated
	}
	if price, ok := parseJSONFloat(raw.UnitPrice); ok && !priceIsInvalid(price) {
		result.UnitPrice = price
		result.UnitPriceSet = true
	}
	if result.Status != model.ItemClassStatusNormal && result.Status != model.ItemClassStatusOutOfStock {
		result.Status = ""
	}
	if len(raw.PreviewCandidates) > 0 && string(raw.PreviewCandidates) != "null" {
		var candidates []smartPartialRawCandidate
		if err := json.Unmarshal(raw.PreviewCandidates, &candidates); err == nil {
			for _, item := range candidates {
				if len(result.PreviewCandidates) >= maxSmartPartialCandidates {
					break
				}
				frameIndex, ok := parseJSONInt(item.FrameIndex)
				if !ok {
					continue
				}
				box := parseJSONFloatSlice(item.Box)
				if _, _, _, _, valid := normalizeSmartPreviewBox(box); !valid {
					continue
				}
				score, _ := parseJSONFloat(item.Score)
				if score < 0 {
					score = 0
				}
				if score > 1 {
					score = 1
				}
				result.PreviewCandidates = append(result.PreviewCandidates, smartPartialCandidate{
					FrameIndex: int(frameIndex),
					Box:        box,
					Reason:     parseJSONString(item.Reason),
					Score:      score,
				})
			}
		}
	}
	if len(result.Warnings) > maxSmartPartialWarnings {
		result.Warnings = result.Warnings[:maxSmartPartialWarnings]
	}
	return result, nil
}

func priceIsInvalid(price float64) bool {
	return price < 0 || price > 1e12 || price != price
}

type smartPartialNote struct {
	Batch       int      `json:"batch"`
	Name        string   `json:"name,omitempty"`
	Description string   `json:"description,omitempty"`
	DetailMD    string   `json:"detail_md,omitempty"`
	UnitPrice   *float64 `json:"unit_price,omitempty"`
	Status      string   `json:"status,omitempty"`
	TagIDs      []int64  `json:"tag_ids,omitempty"`
	Warnings    []string `json:"warnings,omitempty"`
}

func buildSmartMergeUserText(text string, notes []smartPartialNote, candidates []smartMergeCandidate, maxInputTokens int) (string, error) {
	render := func(noteList []smartPartialNote) string {
		var b strings.Builder
		if strings.TrimSpace(text) == "" {
			b.WriteString("物品信息文本：（无）\n\n")
		} else {
			b.WriteString("物品信息文本：\n")
			b.WriteString(text)
			b.WriteString("\n\n")
		}
		b.WriteString("各批次局部识别结果（按从上到下顺序）：\n")
		if raw, err := json.Marshal(noteList); err == nil {
			b.Write(raw)
		}
		b.WriteString("\n\n候选预览图列表：\n")
		if len(candidates) == 0 {
			b.WriteString("（无）\n")
		} else {
			for _, candidate := range candidates {
				fmt.Fprintf(&b, "- id=%s frame_index=%d box=%v score=%.2f reason=%s\n",
					candidate.ID, candidate.FrameIndex, candidate.Box, candidate.Score, candidate.Reason)
			}
		}
		b.WriteString("\n请合并以上信息并输出最终 JSON。")
		return b.String()
	}
	noteList := append([]smartPartialNote(nil), notes...)
	rendered := render(noteList)
	if maxInputTokens <= 0 || estimateSmartTokens(rendered) <= maxInputTokens {
		return rendered, nil
	}
	for round := 0; round < 16; round++ {
		changed := false
		for i := range noteList {
			runes := []rune(noteList[i].DetailMD)
			if len(runes) == 0 {
				continue
			}
			changed = true
			if len(runes) > 60 {
				noteList[i].DetailMD = string(runes[:len(runes)/2]) + "…"
			} else {
				noteList[i].DetailMD = ""
			}
		}
		rendered = render(noteList)
		if estimateSmartTokens(rendered) <= maxInputTokens {
			return rendered, nil
		}
		if !changed {
			break
		}
	}
	for round := 0; round < 12; round++ {
		changed := false
		for i := range noteList {
			runes := []rune(noteList[i].Description)
			if len(runes) == 0 {
				continue
			}
			changed = true
			if len(runes) > 40 {
				noteList[i].Description = string(runes[:len(runes)/2]) + "…"
			} else {
				noteList[i].Description = ""
			}
		}
		rendered = render(noteList)
		if estimateSmartTokens(rendered) <= maxInputTokens {
			return rendered, nil
		}
		if !changed {
			break
		}
	}
	if estimateSmartTokens(rendered) > maxInputTokens {
		return "", apperr.SmartItemClassContextTooSmall
	}
	return rendered, nil
}

func (s *Service) chatCompletionSmartRetryResult(ctx context.Context, options llmChatRequestOptions) (*llmChatResult, error) {
	result, err := s.chatCompletionResult(ctx, options)
	if err == nil || ctx.Err() != nil {
		return result, err
	}
	e := apperr.From(err)
	if e == apperr.LLMTimeout || e == apperr.LLMRequestFailed {
		return s.chatCompletionResult(ctx, options)
	}
	return result, err
}

func (s *Service) extractSmartBatch(
	ctx context.Context,
	setting *model.LLMSetting,
	apiKey string,
	labelOptions []smartLabelOption,
	batchIndex, totalBatches, startFrame, endFrame, totalFrames int,
	frames []preparedSmartImage,
) (smartPartialResult, error) {
	budgets := resolveLLMTokenBudgets(setting)
	partialChars, _ := smartDetailCharLimits(budgets)
	images := make([]llmChatImage, 0, len(frames))
	for _, frame := range frames {
		images = append(images, llmChatImage{Mime: frame.Mime, Data: frame.Data})
	}
	userText := fmt.Sprintf("%s\n当前批次帧范围：%d-%d（总帧数 %d）。", buildSmartPartialUserText(batchIndex, totalBatches, len(frames)), startFrame, endFrame-1, totalFrames)
	options := llmChatRequestOptions{
		BaseURL:        setting.BaseURL,
		APIKey:         apiKey,
		Model:          setting.Model,
		TimeoutSeconds: setting.TimeoutSeconds,
		SystemPrompt:   buildSmartPartialSystemPrompt(labelOptions, partialChars),
		UserText:       userText,
		Images:         images,
		Temperature:    0.1,
		MaxTokens:      budgets.PartialMaxTokens,
	}
	result, err := s.chatCompletionSmartRetryResult(ctx, options)
	if err != nil {
		return smartPartialResult{}, err
	}
	partial, parseErr := parseSmartPartialWithLimit(result.Content, partialChars)
	if parseErr == nil && result.FinishReason != "length" {
		return partial, nil
	}
	if ctx.Err() != nil {
		return smartPartialResult{}, ctx.Err()
	}
	if parseErr == nil {
		parseErr = apperr.LLMResponseInvalid
	}
	s.logSmartParseWarning("partial", parseErr, result.FinishReason, result.Content,
		"batch", batchIndex+1, "total_batches", totalBatches, "max_tokens", budgets.PartialMaxTokens)
	retryOptions := options
	if result.FinishReason == "length" {
		escalated := min(budgets.MaxOutputTokens, max(budgets.PartialMaxTokens*2, 32768))
		if escalated > retryOptions.MaxTokens {
			retryOptions.MaxTokens = escalated
		}
	}
	retryOptions.UserText = fmt.Sprintf("%s\n\n注意：上次输出不完整或不是合法 JSON。请只输出一个完整合法的 JSON 对象，不要输出任何额外文字，detail_md 不超过 %d 字，确保所有引号和括号闭合。", userText, partialChars)
	retryResult, retryErr := s.chatCompletionSmartRetryResult(ctx, retryOptions)
	if retryErr != nil {
		return smartPartialResult{}, retryErr
	}
	partial, parseErr = parseSmartPartialWithLimit(retryResult.Content, partialChars)
	if parseErr != nil {
		s.logSmartParseWarning("partial_retry", parseErr, retryResult.FinishReason, retryResult.Content,
			"batch", batchIndex+1, "total_batches", totalBatches, "max_tokens", budgets.PartialMaxTokens)
		return smartPartialResult{}, parseErr
	}
	return partial, nil
}
func selectSmartPreviewCandidate(rawID json.RawMessage, candidates []smartMergeCandidate) (*smartMergeCandidate, []string) {
	warnings := make([]string, 0)
	if len(candidates) == 0 {
		return nil, warnings
	}
	id := strings.TrimSpace(parseJSONString(rawID))
	if id != "" {
		for i := range candidates {
			if strings.EqualFold(candidates[i].ID, id) {
				return &candidates[i], warnings
			}
		}
		warnings = appendSmartWarning(warnings, "大模型选择的预览候选无效，已自动选择最佳候选")
	}
	best := 0
	for i := 1; i < len(candidates); i++ {
		if candidates[i].Score > candidates[best].Score {
			best = i
		}
	}
	return &candidates[best], warnings
}

func (s *Service) parseSmartPreparedFramesBatched(
	task *smartParseTask,
	setting *model.LLMSetting,
	apiKey string,
	labelOptions []smartLabelOption,
	labelSet map[int64]struct{},
	prepared []preparedSmartImage,
) (*SmartItemClassParseResult, error) {
	m := s.smartTasks
	totalFrames := len(prepared)
	totalBatches := (totalFrames + maxSmartBatchFrames - 1) / maxSmartBatchFrames
	m.setProgress(task, totalFrames, totalBatches)
	m.markStage(task, SmartTaskStageExtracting)

	results := make([]smartPartialResult, totalBatches)
	workerCount := min(maxSmartBatchConcurrency, totalBatches)
	jobs := make(chan int)
	childCtx, cancel := context.WithCancel(task.ctx)
	defer cancel()
	var wg sync.WaitGroup
	var failOnce sync.Once
	var firstErr error
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for batchIndex := range jobs {
				if childCtx.Err() != nil {
					return
				}
				start := batchIndex * maxSmartBatchFrames
				end := min(start+maxSmartBatchFrames, totalFrames)
				partial, err := s.extractSmartBatch(
					childCtx, setting, apiKey, labelOptions,
					batchIndex, totalBatches, start, end, totalFrames, prepared[start:end],
				)
				if err != nil {
					failOnce.Do(func() {
						firstErr = err
						cancel()
					})
					return
				}
				results[batchIndex] = partial
				m.addProcessed(task, 1, end-start)
			}
		}()
	}
	for batchIndex := 0; batchIndex < totalBatches; batchIndex++ {
		select {
		case jobs <- batchIndex:
		case <-childCtx.Done():
			break
		}
		if childCtx.Err() != nil {
			break
		}
	}
	close(jobs)
	wg.Wait()
	if firstErr != nil {
		return nil, firstErr
	}
	if task.ctx.Err() != nil {
		return nil, task.ctx.Err()
	}
	m.markStage(task, SmartTaskStageMerging)

	notes := make([]smartPartialNote, 0, totalBatches)
	candidates := make([]smartMergeCandidate, 0)
	for batchIndex, partial := range results {
		note := smartPartialNote{
			Batch:       batchIndex + 1,
			Name:        partial.Name,
			Description: partial.Description,
			DetailMD:    partial.DetailMD,
			Status:      partial.Status,
			TagIDs:      partial.TagIDs,
			Warnings:    partial.Warnings,
		}
		if partial.UnitPriceSet {
			price := partial.UnitPrice
			note.UnitPrice = &price
		}
		notes = append(notes, note)
		batchStart := batchIndex * maxSmartBatchFrames
		batchLen := min(maxSmartBatchFrames, totalFrames-batchStart)
		for _, candidate := range partial.PreviewCandidates {
			if candidate.FrameIndex < 0 || candidate.FrameIndex >= batchLen {
				continue
			}
			frameIndex := batchStart + candidate.FrameIndex
			if frameIndex < 0 || frameIndex >= totalFrames {
				continue
			}
			candidates = append(candidates, smartMergeCandidate{
				ID:         fmt.Sprintf("C%d", len(candidates)),
				FrameIndex: frameIndex,
				Box:        candidate.Box,
				Reason:     candidate.Reason,
				Score:      candidate.Score,
			})
		}
	}

	budgets := resolveLLMTokenBudgets(setting)
	_, mergeChars := smartDetailCharLimits(budgets)
	mergeUserText, err := buildSmartMergeUserText(task.text, notes, candidates, budgets.MaxInputTokens)
	if err != nil {
		return nil, err
	}
	mergeOptions := llmChatRequestOptions{
		BaseURL:        setting.BaseURL,
		APIKey:         apiKey,
		Model:          setting.Model,
		TimeoutSeconds: setting.TimeoutSeconds,
		SystemPrompt:   buildSmartMergeSystemPrompt(labelOptions, mergeChars),
		UserText:       mergeUserText,
		Temperature:    0.1,
		MaxTokens:      budgets.MergeMaxTokens,
	}
	parseMerge := func(content string) (*smartMergeRawResponse, error) {
		jsonText, err := extractSmartJSONObject(content)
		if err != nil {
			return nil, err
		}
		var raw smartMergeRawResponse
		if err := json.Unmarshal([]byte(jsonText), &raw); err != nil {
			return nil, apperr.LLMResponseInvalid
		}
		return &raw, nil
	}
	result, err := s.chatCompletionSmartRetryResult(task.ctx, mergeOptions)
	if err != nil {
		return nil, err
	}
	raw, parseErr := parseMerge(result.Content)
	if parseErr != nil || result.FinishReason == "length" {
		if task.ctx.Err() != nil {
			return nil, task.ctx.Err()
		}
		if parseErr == nil {
			parseErr = apperr.LLMResponseInvalid
		}
		s.logSmartParseWarning("merge", parseErr, result.FinishReason, result.Content,
			"max_tokens", budgets.MergeMaxTokens, "batches", totalBatches)
		retryOptions := mergeOptions
		retryOptions.UserText = fmt.Sprintf("%s\n\n注意：上次输出不完整或不是合法 JSON。请只输出一个完整合法的 JSON 对象，不要输出任何额外文字，detail_md 不超过 %d 字，确保所有引号和括号闭合。", mergeUserText, mergeChars)
		retryResult, retryErr := s.chatCompletionSmartRetryResult(task.ctx, retryOptions)
		if retryErr != nil {
			return nil, retryErr
		}
		raw, parseErr = parseMerge(retryResult.Content)
		if parseErr != nil {
			s.logSmartParseWarning("merge_retry", parseErr, retryResult.FinishReason, retryResult.Content,
				"max_tokens", budgets.MergeMaxTokens, "batches", totalBatches)
			return nil, parseErr
		}
	}
	fields, warnings := normalizeSmartFields(raw.smartRawFields, labelSet)
	for _, note := range notes {
		for _, warning := range note.Warnings {
			warnings = appendSmartWarning(warnings, warning)
		}
	}

	selected, selectionWarnings := selectSmartPreviewCandidate(raw.PreviewCandidateID, candidates)
	for _, warning := range selectionWarnings {
		warnings = appendSmartWarning(warnings, warning)
	}
	var preview SmartItemClassPreview
	if selected != nil {
		preview, warnings = buildSmartPreview(prepared, selected.FrameIndex, true, selected.Box, warnings)
	} else if len(prepared) > 0 {
		preview, warnings = buildSmartPreview(prepared, 0, false, nil, warnings)
	} else {
		preview = SmartItemClassPreview{Available: false}
	}
	return &SmartItemClassParseResult{
		Class:    fields,
		Preview:  preview,
		Warnings: warnings,
	}, nil
}
