package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
	"gitee.com/eastsirius/alchemist-arsenal/internal/imageicon"
	"gitee.com/eastsirius/alchemist-arsenal/internal/model"
)

// SmartItemClassImage 是上传的物品类信息图片。
type SmartItemClassImage struct {
	Filename string
	Data     []byte
}

// SmartItemClassParseInput 是智能解析请求。
type SmartItemClassParseInput struct {
	Text   string
	Images []SmartItemClassImage
}

// SmartItemClassFields 是大模型解析出的物品类字段。
type SmartItemClassFields struct {
	Name           string  `json:"name"`
	Description    string  `json:"description"`
	DetailMD       string  `json:"detail_md"`
	UnitPriceCents int64   `json:"unit_price_cents"`
	Status         string  `json:"status"`
	TagIDs         []int64 `json:"tag_ids"`
}

// SmartItemClassPreview 是截取后的预览图。
type SmartItemClassPreview struct {
	Available  bool   `json:"available"`
	Mime       string `json:"mime,omitempty"`
	DataBase64 string `json:"data_base64,omitempty"`
}

// SmartItemClassParseResult 是智能解析结果。
type SmartItemClassParseResult struct {
	Class    SmartItemClassFields  `json:"class"`
	Preview  SmartItemClassPreview `json:"preview"`
	Warnings []string              `json:"warnings"`
}

type preparedSmartImage struct {
	Mime string
	Data []byte
}

type smartLabelOption struct {
	ID       int64
	TypeName string
	Name     string
}

type smartRawFields struct {
	Name        json.RawMessage `json:"name"`
	Description json.RawMessage `json:"description"`
	DetailMD    json.RawMessage `json:"detail_md"`
	UnitPrice   json.RawMessage `json:"unit_price"`
	Status      json.RawMessage `json:"status"`
	TagIDs      json.RawMessage `json:"tag_ids"`
	Warnings    json.RawMessage `json:"warnings"`
}

type smartParseRawResponse struct {
	smartRawFields
	PreviewSourceIndex json.RawMessage `json:"preview_source_index"`
	PreviewBox         json.RawMessage `json:"preview_box"`
}

type smartMergeRawResponse struct {
	smartRawFields
	PreviewCandidateID json.RawMessage `json:"preview_candidate_id"`
}

func (s *Service) workspaceLabelOptions(ctx context.Context, workspaceID int64) ([]smartLabelOption, map[int64]struct{}, error) {
	types, err := s.store.LabelTypesByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, nil, err
	}
	options := make([]smartLabelOption, 0)
	labelSet := make(map[int64]struct{})
	for _, typ := range types {
		labels, err := s.store.LabelsByType(ctx, workspaceID, typ.ID)
		if err != nil {
			return nil, nil, err
		}
		for _, label := range labels {
			options = append(options, smartLabelOption{ID: label.ID, TypeName: typ.Name, Name: label.Name})
			labelSet[label.ID] = struct{}{}
		}
	}
	return options, labelSet, nil
}

func buildSmartItemClassSystemPrompt(labels []smartLabelOption) string {
	var b strings.Builder
	b.WriteString("你是一个物品管理系统的“物品类信息提取助手”。请根据用户提供的物品信息文本和图片，提取并整理物品类的基础信息。\n")
	b.WriteString("如果提供了多张图片，它们可能是同一张长截图从上到下的连续片段，内容可能存在重叠，请综合全部图片合并提取，避免重复和遗漏。\n")
	b.WriteString("只输出一个 JSON 对象，不要输出 Markdown 代码块、解释或其他文字。\n")
	b.WriteString("JSON 字段定义：\n")
	b.WriteString("- name：物品类名称，简洁清晰，保留型号、规格等关键信息；\n")
	b.WriteString("- description：物品类简介，不超过 200 字；\n")
	b.WriteString("- detail_md：物品类详情 Markdown，可包含规格参数、用途、注意事项等；信息不足时输出空字符串，不要编造资料中不存在的信息；\n")
	b.WriteString("- unit_price：单价（元，数字）；无法确定时输出 0；\n")
	b.WriteString("- status：状态，只能是 normal（正常）或 out_of_stock（断货），默认 normal；\n")
	b.WriteString("- tag_ids：从下方提供的当前工作空间标签列表中选择匹配的标签 ID 数组，没有匹配时输出 []，禁止编造 ID；\n")
	b.WriteString("- preview_source_index：预览图来源图片的序号（从 0 开始），无图片时输出 0；\n")
	b.WriteString("- preview_box：预览图裁切框，格式为 [x, y, width, height]，均为 0-1 之间的归一化数值，框选最主要的物品主体；无图片或无法判断时输出 null；\n")
	b.WriteString("- warnings：需要提醒用户的信息数组，没有时输出 []。\n\n")
	writeSmartLabelList(&b, labels)
	return b.String()
}

func writeSmartLabelList(b *strings.Builder, labels []smartLabelOption) {
	b.WriteString("当前工作空间可匹配的标签列表：\n")
	if len(labels) == 0 {
		b.WriteString("（当前工作空间没有可用标签，tag_ids 必须返回 []）\n")
		return
	}
	for _, label := range labels {
		fmt.Fprintf(b, "- id=%d 类型=%s 名称=%s\n", label.ID, label.TypeName, label.Name)
	}
}

func buildSmartItemClassUserText(text string, imageCount int) string {
	text = strings.TrimSpace(text)
	switch {
	case text == "" && imageCount > 0:
		return fmt.Sprintf("请根据以下 %d 张物品信息图片识别物品类信息。", imageCount)
	case text != "" && imageCount == 0:
		return "物品信息文本：\n" + text
	case text != "":
		return fmt.Sprintf("物品信息文本：\n%s\n\n请结合上述文本与下面 %d 张物品信息图片识别物品类信息。", text, imageCount)
	default:
		return ""
	}
}

func stripSmartThinkBlocks(content string) string {
	for {
		start := strings.Index(content, "<think>")
		if start < 0 {
			break
		}
		rest := content[start+len("<think>"):]
		end := strings.Index(rest, "</think>")
		if end < 0 {
			content = content[:start]
			break
		}
		content = content[:start] + rest[end+len("</think>"):]
	}
	return content
}

func findBalancedJSONObject(content string, start int) (string, bool) {
	depth := 0
	inString := false
	escaped := false
	for i := start; i < len(content); i++ {
		ch := content[i]
		if inString {
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == '"' {
				inString = false
			}
			continue
		}
		switch ch {
		case '"':
			inString = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				candidate := content[start : i+1]
				if json.Valid([]byte(candidate)) {
					return candidate, true
				}
				return "", false
			}
		}
	}
	return "", false
}

func extractSmartJSONObject(content string) (string, error) {
	trimmed := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(content), "\ufeff"))
	trimmed = stripSmartThinkBlocks(trimmed)
	for i := 0; i < len(trimmed); i++ {
		if trimmed[i] != '{' {
			continue
		}
		if object, ok := findBalancedJSONObject(trimmed, i); ok {
			return object, nil
		}
	}
	return "", apperr.LLMResponseInvalid
}

func estimateSmartTokens(text string) int {
	ascii := 0
	nonASCII := 0
	for _, r := range text {
		if r <= 0x7f {
			ascii++
		} else {
			nonASCII++
		}
	}
	return nonASCII + (ascii+2)/3
}

func previewSmartContent(content string) string {
	runes := []rune(content)
	if len(runes) <= 500 {
		return content
	}
	return string(runes[:300]) + " ... " + string(runes[len(runes)-150:])
}

func (s *Service) logSmartParseWarning(stage string, err error, finishReason, content string, extra ...any) {
	if s.log == nil {
		return
	}
	args := []any{
		"stage", stage,
		"error", err,
		"finish_reason", finishReason,
		"content_len", len(content),
		"content_preview", previewSmartContent(content),
	}
	args = append(args, extra...)
	s.log.Warn("大模型解析响应无效", args...)
}

func parseJSONString(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var value string
	if err := json.Unmarshal(raw, &value); err == nil {
		return strings.TrimSpace(value)
	}
	return ""
}

func parseJSONFloat(raw json.RawMessage) (float64, bool) {
	if len(raw) == 0 || string(raw) == "null" {
		return 0, false
	}
	var number float64
	if err := json.Unmarshal(raw, &number); err == nil {
		return number, true
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		value, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
		if err == nil {
			return value, true
		}
	}
	return 0, false
}

func parseJSONInt(raw json.RawMessage) (int64, bool) {
	value, ok := parseJSONFloat(raw)
	if !ok {
		return 0, false
	}
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, false
	}
	return int64(math.Trunc(value)), true
}

func parseJSONIntSlice(raw json.RawMessage) []int64 {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var numbers []json.RawMessage
	if err := json.Unmarshal(raw, &numbers); err == nil {
		values := make([]int64, 0, len(numbers))
		for _, item := range numbers {
			if value, ok := parseJSONInt(item); ok {
				values = append(values, value)
			}
		}
		return values
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		fields := strings.FieldsFunc(text, func(r rune) bool {
			return r == ',' || r == '，' || r == ' ' || r == '\t' || r == '\n'
		})
		values := make([]int64, 0, len(fields))
		for _, field := range fields {
			if value, err := strconv.ParseInt(strings.TrimSpace(field), 10, 64); err == nil {
				values = append(values, value)
			}
		}
		return values
	}
	return nil
}

func parseJSONFloatSlice(raw json.RawMessage) []float64 {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var numbers []json.RawMessage
	if err := json.Unmarshal(raw, &numbers); err != nil {
		return nil
	}
	values := make([]float64, 0, len(numbers))
	for _, item := range numbers {
		value, ok := parseJSONFloat(item)
		if !ok || math.IsNaN(value) || math.IsInf(value, 0) {
			return nil
		}
		values = append(values, value)
	}
	return values
}

func parseJSONStringSlice(raw json.RawMessage) []string {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var values []string
	if err := json.Unmarshal(raw, &values); err == nil {
		return values
	}
	var single string
	if err := json.Unmarshal(raw, &single); err == nil && strings.TrimSpace(single) != "" {
		return []string{single}
	}
	return nil
}

func appendSmartWarning(warnings []string, message string) []string {
	message = strings.TrimSpace(message)
	if message == "" {
		return warnings
	}
	for _, existing := range warnings {
		if existing == message {
			return warnings
		}
	}
	if len(warnings) >= maxSmartPreviewWarnings {
		return warnings
	}
	return append(warnings, message)
}

func truncateRunes(value string, limit int) (string, bool) {
	if utf8.RuneCountInString(value) <= limit {
		return value, false
	}
	runes := []rune(value)
	return string(runes[:limit]), true
}

func normalizeSmartPreviewBox(box []float64) (float64, float64, float64, float64, bool) {
	if len(box) != 4 {
		return 0, 0, 0, 0, false
	}
	x, y, w, h := box[0], box[1], box[2], box[3]
	for _, value := range box {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return 0, 0, 0, 0, false
		}
	}
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	if x >= 1 || y >= 1 || w <= 0 || h <= 0 {
		return 0, 0, 0, 0, false
	}
	if x+w > 1 {
		w = 1 - x
	}
	if y+h > 1 {
		h = 1 - y
	}
	if w < smartPreviewBoxMinSide || h < smartPreviewBoxMinSide {
		return 0, 0, 0, 0, false
	}
	return x, y, w, h, true
}

func encodePreviewJPEG(src image.Image, maxDim, maxBytes int) ([]byte, error) {
	bounds := src.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width <= 0 || height <= 0 {
		return nil, errors.New("empty image")
	}
	scale := 1.0
	if width > maxDim || height > maxDim {
		scale = math.Min(float64(maxDim)/float64(width), float64(maxDim)/float64(height))
	}
	targetWidth := max(1, int(math.Round(float64(width)*scale)))
	targetHeight := max(1, int(math.Round(float64(height)*scale)))

	for attempt := 0; attempt < 4; attempt++ {
		canvas := image.NewRGBA(image.Rect(0, 0, targetWidth, targetHeight))
		for i := 0; i < len(canvas.Pix); i += 4 {
			canvas.Pix[i] = 255
			canvas.Pix[i+1] = 255
			canvas.Pix[i+2] = 255
			canvas.Pix[i+3] = 255
		}
		if targetWidth == width && targetHeight == height {
			xdraw.Draw(canvas, canvas.Bounds(), src, bounds.Min, xdraw.Over)
		} else {
			xdraw.CatmullRom.Scale(canvas, canvas.Bounds(), src, bounds, xdraw.Over, nil)
		}
		for _, quality := range []int{85, 75, 65, 55} {
			var buf bytes.Buffer
			if err := jpeg.Encode(&buf, canvas, &jpeg.Options{Quality: quality}); err != nil {
				return nil, err
			}
			if buf.Len() <= maxBytes {
				return buf.Bytes(), nil
			}
		}
		targetWidth = max(1, int(math.Round(float64(targetWidth)*0.8)))
		targetHeight = max(1, int(math.Round(float64(targetHeight)*0.8)))
	}
	return nil, errors.New("preview image too large")
}

func cropPreviewImage(img image.Image, box []float64) (image.Image, bool) {
	x, y, w, h, ok := normalizeSmartPreviewBox(box)
	if !ok {
		return img, false
	}
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	x0 := bounds.Min.X + int(math.Floor(x*float64(width)))
	y0 := bounds.Min.Y + int(math.Floor(y*float64(height)))
	x1 := bounds.Min.X + int(math.Ceil((x+w)*float64(width)))
	y1 := bounds.Min.Y + int(math.Ceil((y+h)*float64(height)))
	pad := int(math.Round(smartPreviewPaddingRatio * math.Min(float64(width), float64(height))))
	x0 -= pad
	y0 -= pad
	x1 += pad
	y1 += pad
	if x0 < bounds.Min.X {
		x0 = bounds.Min.X
	}
	if y0 < bounds.Min.Y {
		y0 = bounds.Min.Y
	}
	if x1 > bounds.Max.X {
		x1 = bounds.Max.X
	}
	if y1 > bounds.Max.Y {
		y1 = bounds.Max.Y
	}
	if x1-x0 < 2 || y1-y0 < 2 {
		return img, false
	}
	rect := image.Rect(x0, y0, x1, y1)
	if sub, ok := img.(interface {
		SubImage(image.Rectangle) image.Image
	}); ok {
		return sub.SubImage(rect), true
	}
	return img, false
}

func buildSmartPreview(images []preparedSmartImage, sourceIndex int, sourceIndexProvided bool, box []float64, warnings []string) (SmartItemClassPreview, []string) {
	if len(images) == 0 {
		return SmartItemClassPreview{Available: false}, warnings
	}
	index := sourceIndex
	if !sourceIndexProvided || index < 0 || index >= len(images) {
		if sourceIndexProvided {
			warnings = appendSmartWarning(warnings, "预览图来源图片序号无效，已使用第一张图片")
		}
		index = 0
	}
	raw := images[index].Data
	decoded, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		warnings = appendSmartWarning(warnings, "信息图片无法解码，未能生成预览图")
		return SmartItemClassPreview{Available: false}, warnings
	}

	selected := decoded
	boxApplied := false
	if len(box) > 0 {
		cropped, ok := cropPreviewImage(decoded, box)
		if ok {
			selected = cropped
			boxApplied = true
		} else {
			warnings = appendSmartWarning(warnings, "未能识别有效的预览图裁切区域，已使用原图")
		}
	} else {
		warnings = appendSmartWarning(warnings, "大模型未返回预览图裁切区域，已使用原图")
	}

	encoded, encodeErr := encodePreviewJPEG(selected, maxSmartPreviewDimension, maxSmartPreviewBytes)
	if encodeErr != nil && boxApplied {
		encoded, encodeErr = encodePreviewJPEG(decoded, maxSmartPreviewDimension, maxSmartPreviewBytes)
		if encodeErr == nil {
			warnings = appendSmartWarning(warnings, "预览图裁切处理失败，已使用原图")
		}
	}
	if encodeErr != nil {
		warnings = appendSmartWarning(warnings, "预览图生成失败，请手动上传预览图")
		return SmartItemClassPreview{Available: false}, warnings
	}
	return SmartItemClassPreview{
		Available:  true,
		Mime:       "image/jpeg",
		DataBase64: base64.StdEncoding.EncodeToString(encoded),
	}, warnings
}

func normalizeSmartFields(raw smartRawFields, labelSet map[int64]struct{}) (SmartItemClassFields, []string) {
	warnings := make([]string, 0)
	for _, warning := range parseJSONStringSlice(raw.Warnings) {
		warnings = appendSmartWarning(warnings, warning)
	}

	fields := SmartItemClassFields{Status: model.ItemClassStatusNormal, TagIDs: []int64{}}
	fields.Name = parseJSONString(raw.Name)
	if truncated, ok := truncateRunes(fields.Name, maxItemClassNameLength); ok {
		fields.Name = strings.TrimSpace(truncated)
		warnings = appendSmartWarning(warnings, "物品类名称过长，已截断")
	}
	if fields.Name == "" {
		warnings = appendSmartWarning(warnings, "未能识别物品类名称，请手动填写")
	}

	fields.Description = parseJSONString(raw.Description)
	if truncated, ok := truncateRunes(fields.Description, 1024); ok {
		fields.Description = truncated
		warnings = appendSmartWarning(warnings, "物品类简介过长，已截断")
	}

	fields.DetailMD = strings.TrimSpace(parseJSONString(raw.DetailMD))
	if truncated, ok := truncateRunes(fields.DetailMD, maxItemDetailLength); ok {
		fields.DetailMD = truncated
		warnings = appendSmartWarning(warnings, "详情内容过长，已截断")
	}

	if price, ok := parseJSONFloat(raw.UnitPrice); ok {
		if math.IsNaN(price) || math.IsInf(price, 0) || price < 0 || price > 1e12 {
			warnings = appendSmartWarning(warnings, "未能识别有效的单价，已设为 0")
		} else {
			fields.UnitPriceCents = int64(math.Round(price * 100))
		}
	}

	status := strings.ToLower(parseJSONString(raw.Status))
	switch status {
	case "", "normal":
		fields.Status = model.ItemClassStatusNormal
	case "out_of_stock":
		fields.Status = model.ItemClassStatusOutOfStock
	default:
		warnings = appendSmartWarning(warnings, "状态无法识别，已设为正常")
		fields.Status = model.ItemClassStatusNormal
	}

	seenTags := make(map[int64]struct{})
	ignoredTag := false
	for _, tagID := range parseJSONIntSlice(raw.TagIDs) {
		if _, exists := labelSet[tagID]; !exists {
			ignoredTag = true
			continue
		}
		if _, duplicate := seenTags[tagID]; duplicate {
			continue
		}
		seenTags[tagID] = struct{}{}
		fields.TagIDs = append(fields.TagIDs, tagID)
	}
	if ignoredTag {
		warnings = appendSmartWarning(warnings, "部分识别标签不存在，已忽略")
	}
	return fields, warnings
}

func (s *Service) parseSmartFramesSingle(
	ctx context.Context,
	setting *model.LLMSetting,
	apiKey string,
	labelOptions []smartLabelOption,
	labelSet map[int64]struct{},
	text string,
	prepared []preparedSmartImage,
) (*SmartItemClassParseResult, error) {
	budgets := resolveLLMTokenBudgets(setting)
	_, detailChars := smartDetailCharLimits(budgets)
	systemPrompt := buildSmartItemClassSystemPrompt(labelOptions)
	userText := buildSmartItemClassUserText(text, len(prepared))
	if estimateSmartTokens(systemPrompt)+estimateSmartTokens(userText)+len(prepared)*3000 > budgets.MaxInputTokens {
		return nil, apperr.SmartItemClassContextTooSmall
	}
	chatImages := make([]llmChatImage, 0, len(prepared))
	for _, image := range prepared {
		chatImages = append(chatImages, llmChatImage{Mime: image.Mime, Data: image.Data})
	}
	options := llmChatRequestOptions{
		BaseURL:        setting.BaseURL,
		APIKey:         apiKey,
		Model:          setting.Model,
		TimeoutSeconds: setting.TimeoutSeconds,
		SystemPrompt:   systemPrompt,
		UserText:       userText,
		Images:         chatImages,
		Temperature:    0.1,
		MaxTokens:      budgets.SingleMaxTokens,
	}
	parseResult := func(content string) (*SmartItemClassParseResult, error) {
		jsonText, err := extractSmartJSONObject(content)
		if err != nil {
			return nil, err
		}
		var raw smartParseRawResponse
		if err := json.Unmarshal([]byte(jsonText), &raw); err != nil {
			return nil, apperr.LLMResponseInvalid
		}
		fields, warnings := normalizeSmartFields(raw.smartRawFields, labelSet)
		sourceIndex, sourceIndexOK := parseJSONInt(raw.PreviewSourceIndex)
		box := parseJSONFloatSlice(raw.PreviewBox)
		preview, warnings := buildSmartPreview(prepared, int(sourceIndex), sourceIndexOK, box, warnings)
		return &SmartItemClassParseResult{
			Class:    fields,
			Preview:  preview,
			Warnings: warnings,
		}, nil
	}

	result, err := s.chatCompletionSmartRetryResult(ctx, options)
	if err != nil {
		return nil, err
	}
	parsed, parseErr := parseResult(result.Content)
	if parseErr == nil && result.FinishReason != "length" {
		return parsed, nil
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if parseErr == nil {
		parseErr = apperr.LLMResponseInvalid
	}
	s.logSmartParseWarning("single", parseErr, result.FinishReason, result.Content, "max_tokens", budgets.SingleMaxTokens)
	retryOptions := options
	retryOptions.UserText = fmt.Sprintf("%s\n\n注意：上次输出不完整或不是合法 JSON。请只输出一个完整合法的 JSON 对象，不要输出任何额外文字，detail_md 控制在 %d 字以内，确保所有引号和括号闭合。", userText, detailChars)
	retryResult, retryErr := s.chatCompletionSmartRetryResult(ctx, retryOptions)
	if retryErr != nil {
		return nil, retryErr
	}
	parsed, parseErr = parseResult(retryResult.Content)
	if parseErr != nil {
		s.logSmartParseWarning("single_retry", parseErr, retryResult.FinishReason, retryResult.Content, "max_tokens", budgets.SingleMaxTokens)
		return nil, parseErr
	}
	return parsed, nil
}

// ParseSmartItemClass 同步解析普通图片或纯文本；长截图需使用异步任务。
func (s *Service) ParseSmartItemClass(ctx context.Context, user *model.User, workspaceID int64, in SmartItemClassParseInput) (*SmartItemClassParseResult, error) {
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

	prepared := make([]preparedSmartImage, 0, len(in.Images))
	for _, image := range in.Images {
		if len(image.Data) == 0 {
			return nil, apperr.SmartItemClassImageTypeInvalid
		}
		if len(image.Data) > maxSmartItemClassImageBytes {
			return nil, apperr.SmartItemClassImageTooLarge
		}
		mimeType, _, ok := imageicon.Detect(image.Data)
		if !ok {
			return nil, apperr.SmartItemClassImageTypeInvalid
		}
		cfg, err := imageicon.DecodeConfig(image.Data)
		if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
			return nil, apperr.SmartItemClassImageTypeInvalid
		}
		if _, err := validateSmartImageDimensions(cfg.Width, cfg.Height, false); err != nil {
			return nil, err
		}
		prepared = append(prepared, preparedSmartImage{Mime: mimeType, Data: image.Data})
	}

	setting, apiKey, err := s.activeLLMSetting(ctx)
	if err != nil {
		return nil, err
	}
	if len(prepared) > 0 && !setting.VisionEnabled {
		return nil, apperr.LLMVisionNotSupported
	}
	labelOptions, labelSet, err := s.workspaceLabelOptions(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	return s.parseSmartFramesSingle(ctx, setting, apiKey, labelOptions, labelSet, text, prepared)
}
