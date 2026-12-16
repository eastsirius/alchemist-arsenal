package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
	"gitee.com/eastsirius/alchemist-arsenal/internal/imageicon"
	"gitee.com/eastsirius/alchemist-arsenal/internal/model"
	"gitee.com/eastsirius/alchemist-arsenal/internal/store"
)

const (
	maxLabelTemplateNameLength = 64
	maxLabelTemplateElements   = 20
	minLabelTemplateFontSize   = 6
	maxLabelTemplateFontSize   = 32
	minLabelTemplateQrSize     = 25
	labelTemplateSchemaVersion = 1
	maxLabelBackgroundBytes    = 2 * 1024 * 1024
)

const (
	elementTypeText = "text"
	elementTypeQR   = "qrcode"
)

// 内置标签背景 key 白名单，前端资源需与之一一对应。
var builtinLabelBackgrounds = map[string]struct{}{
	"parchment-scroll": {},
	"astrolabe-seal":   {},
	"archive-index":    {},
}

var itemTemplateVariables = map[string]struct{}{
	"item.uid":               {},
	"item.uid_short":         {},
	"item.class_name":        {},
	"item.class_description": {},
	"item.remark":            {},
	"item.container_path":    {},
	"item.status":            {},
	"item.outbound_status":   {},
	"item.created_at":        {},
}

var containerTemplateVariables = map[string]struct{}{
	"container.name":        {},
	"container.type_name":   {},
	"container.path":        {},
	"container.description": {},
	"container.created_at":  {},
}

// LabelTemplateElement 是标签画布元素。文本元素使用 width/height，二维码元素使用 size。
type LabelTemplateElement struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Variable string `json:"variable,omitempty"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Width    int    `json:"width,omitempty"`
	Height   int    `json:"height,omitempty"`
	Size     int    `json:"size,omitempty"`
	Align    string `json:"align,omitempty"`
	FontSize int    `json:"font_size,omitempty"`
	Bold     bool   `json:"bold,omitempty"`
}

// LabelTemplateBackground 是标签模版背景返回结构。
type LabelTemplateBackground struct {
	Kind    string `json:"kind"`
	Builtin string `json:"builtin,omitempty"`
}

// LabelTemplateBackgroundInput 是创建/修改模版时的背景配置，仅支持无背景与内置背景。
type LabelTemplateBackgroundInput struct {
	Kind    string `json:"kind"`
	Builtin string `json:"builtin,omitempty"`
}

// LabelTemplateView 是标签模版返回结构。
type LabelTemplateView struct {
	ID            int64                   `json:"id"`
	WorkspaceID   int64                   `json:"workspace_id"`
	Kind          string                  `json:"kind"`
	Name          string                  `json:"name"`
	PaperSize     string                  `json:"paper_size"`
	Orientation   string                  `json:"orientation"`
	SchemaVersion int                     `json:"schema_version"`
	Elements      []LabelTemplateElement  `json:"elements"`
	Background    LabelTemplateBackground `json:"background"`
	CreatedBy     int64                   `json:"created_by"`
	CreatedAt     time.Time               `json:"created_at"`
	UpdatedAt     time.Time               `json:"updated_at"`
}

// LabelTemplateInput 是创建标签模版的请求体。
type LabelTemplateInput struct {
	Kind        string                        `json:"kind"`
	Name        string                        `json:"name"`
	PaperSize   string                        `json:"paper_size"`
	Orientation string                        `json:"orientation"`
	Elements    []LabelTemplateElement        `json:"elements"`
	Background  *LabelTemplateBackgroundInput `json:"background"`
}

// LabelTemplatePatch 描述可修改的标签模版属性。
type LabelTemplatePatch struct {
	Name        *string                       `json:"name"`
	PaperSize   *string                       `json:"paper_size"`
	Orientation *string                       `json:"orientation"`
	Elements    *[]LabelTemplateElement       `json:"elements"`
	Background  *LabelTemplateBackgroundInput `json:"background"`
}

// LabelTemplateBackgroundContent 是上传背景图读取结果。
type LabelTemplateBackgroundContent struct {
	Reader io.ReadCloser
	Mime   string
	Size   int64
	ETag   string
}

func normalizeLabelTemplateBackground(in *LabelTemplateBackgroundInput) (string, string, error) {
	if in == nil {
		return model.LabelBackgroundNone, "", nil
	}
	kind := strings.TrimSpace(in.Kind)
	if kind == "" {
		kind = model.LabelBackgroundNone
	}
	switch kind {
	case model.LabelBackgroundNone:
		return model.LabelBackgroundNone, "", nil
	case model.LabelBackgroundBuiltin:
		key := strings.TrimSpace(in.Builtin)
		if _, ok := builtinLabelBackgrounds[key]; !ok {
			return "", "", apperr.LabelTemplateBgInvalid
		}
		return model.LabelBackgroundBuiltin, key, nil
	default:
		return "", "", apperr.LabelTemplateBgInvalid
	}
}

// LabelTemplateCanvasSize 返回规格与方向对应的逻辑画布尺寸（点）。
func LabelTemplateCanvasSize(paperSize, orientation string) (int, int, bool) {
	if paperSize != model.LabelPaperDeliQ1A {
		return 0, 0, false
	}
	switch orientation {
	case model.LabelOrientationPortrait:
		return 96, 240, true
	case model.LabelOrientationLandscape:
		return 240, 96, true
	default:
		return 0, 0, false
	}
}

func validLabelTemplateKind(kind string) bool {
	return kind == model.LabelTemplateKindItem || kind == model.LabelTemplateKindContainer
}

func validateLabelTemplateName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", apperr.NameRequired
	}
	if utf8.RuneCountInString(name) > maxLabelTemplateNameLength {
		return "", apperr.LabelTemplateNameTooLong
	}
	return name, nil
}

func validateLabelTemplateElements(kind, paperSize, orientation string, elements []LabelTemplateElement) ([]LabelTemplateElement, error) {
	canvasW, canvasH, ok := LabelTemplateCanvasSize(paperSize, orientation)
	if !ok {
		return nil, apperr.LabelTemplateInvalid
	}
	if len(elements) == 0 || len(elements) > maxLabelTemplateElements {
		return nil, apperr.LabelTemplateInvalid
	}

	variables := itemTemplateVariables
	if kind == model.LabelTemplateKindContainer {
		variables = containerTemplateVariables
	} else if kind != model.LabelTemplateKindItem {
		return nil, apperr.LabelTemplateInvalid
	}

	seenIDs := make(map[string]struct{}, len(elements))
	qrCount := 0
	canonical := make([]LabelTemplateElement, 0, len(elements))

	for _, el := range elements {
		id := strings.TrimSpace(el.ID)
		if id == "" || len(id) > 64 {
			return nil, apperr.LabelTemplateInvalid
		}
		if _, exists := seenIDs[id]; exists {
			return nil, apperr.LabelTemplateInvalid
		}
		seenIDs[id] = struct{}{}

		switch el.Type {
		case elementTypeText:
			if _, ok := variables[el.Variable]; !ok {
				return nil, apperr.LabelTemplateInvalid
			}
			if el.X < 0 || el.Y < 0 || el.Width <= 0 || el.Height <= 0 {
				return nil, apperr.LabelTemplateInvalid
			}
			if el.X+el.Width > canvasW || el.Y+el.Height > canvasH {
				return nil, apperr.LabelTemplateInvalid
			}
			if el.Align != "left" && el.Align != "center" && el.Align != "right" {
				return nil, apperr.LabelTemplateInvalid
			}
			if el.FontSize < minLabelTemplateFontSize || el.FontSize > maxLabelTemplateFontSize {
				return nil, apperr.LabelTemplateInvalid
			}
			canonical = append(canonical, LabelTemplateElement{
				ID:       id,
				Type:     elementTypeText,
				Variable: el.Variable,
				X:        el.X,
				Y:        el.Y,
				Width:    el.Width,
				Height:   el.Height,
				Align:    el.Align,
				FontSize: el.FontSize,
				Bold:     el.Bold,
			})
		case elementTypeQR:
			qrCount++
			if qrCount > 1 {
				return nil, apperr.LabelTemplateInvalid
			}
			if el.X < 0 || el.Y < 0 || el.Size < minLabelTemplateQrSize {
				return nil, apperr.LabelTemplateInvalid
			}
			if el.X+el.Size > canvasW || el.Y+el.Size > canvasH {
				return nil, apperr.LabelTemplateInvalid
			}
			canonical = append(canonical, LabelTemplateElement{
				ID:   id,
				Type: elementTypeQR,
				X:    el.X,
				Y:    el.Y,
				Size: el.Size,
			})
		default:
			return nil, apperr.LabelTemplateInvalid
		}
	}
	return canonical, nil
}

func parseLabelTemplateElements(raw string) ([]LabelTemplateElement, error) {
	var elements []LabelTemplateElement
	if err := json.Unmarshal([]byte(raw), &elements); err != nil {
		return nil, apperr.LabelTemplateInvalid
	}
	if elements == nil {
		elements = []LabelTemplateElement{}
	}
	return elements, nil
}

func marshalLabelTemplateElements(elements []LabelTemplateElement) (string, error) {
	raw, err := json.Marshal(elements)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func (s *Service) labelTemplateView(t *model.LabelTemplate) (*LabelTemplateView, error) {
	elements, err := parseLabelTemplateElements(t.Elements)
	if err != nil {
		return nil, err
	}
	background := LabelTemplateBackground{Kind: t.BackgroundKind}
	if background.Kind == "" {
		background.Kind = model.LabelBackgroundNone
	}
	if background.Kind == model.LabelBackgroundBuiltin {
		background.Builtin = t.BackgroundBuiltin
	}
	return &LabelTemplateView{
		ID:            t.ID,
		WorkspaceID:   t.WorkspaceID,
		Kind:          t.Kind,
		Name:          t.Name,
		PaperSize:     t.PaperSize,
		Orientation:   t.Orientation,
		SchemaVersion: t.SchemaVersion,
		Elements:      elements,
		Background:    background,
		CreatedBy:     t.CreatedBy,
		CreatedAt:     t.CreatedAt,
		UpdatedAt:     t.UpdatedAt,
	}, nil
}

func (s *Service) labelTemplate(ctx context.Context, workspaceID, templateID int64) (*model.LabelTemplate, error) {
	t, err := s.store.LabelTemplateByID(ctx, workspaceID, templateID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, apperr.LabelTemplateNotFound
	}
	if err != nil {
		return nil, err
	}
	return t, nil
}

// ListLabelTemplates 返回工作空间下的标签模版列表。
func (s *Service) ListLabelTemplates(ctx context.Context, user *model.User, workspaceID int64, kind string) ([]LabelTemplateView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, false); err != nil {
		return nil, err
	}
	if kind != "" && !validLabelTemplateKind(kind) {
		return nil, apperr.LabelTemplateInvalid
	}
	rows, err := s.store.LabelTemplatesByWorkspace(ctx, workspaceID, kind)
	if err != nil {
		return nil, err
	}
	views := make([]LabelTemplateView, 0, len(rows))
	for i := range rows {
		view, err := s.labelTemplateView(&rows[i])
		if err != nil {
			return nil, err
		}
		views = append(views, *view)
	}
	return views, nil
}

// LabelTemplate 返回标签模版详情。
func (s *Service) LabelTemplate(ctx context.Context, user *model.User, workspaceID, templateID int64) (*LabelTemplateView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, false); err != nil {
		return nil, err
	}
	t, err := s.labelTemplate(ctx, workspaceID, templateID)
	if err != nil {
		return nil, err
	}
	return s.labelTemplateView(t)
}

// CreateLabelTemplate 创建标签模版。
func (s *Service) CreateLabelTemplate(ctx context.Context, user *model.User, workspaceID int64, in LabelTemplateInput) (*LabelTemplateView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	if !validLabelTemplateKind(in.Kind) {
		return nil, apperr.LabelTemplateInvalid
	}
	name, err := validateLabelTemplateName(in.Name)
	if err != nil {
		return nil, err
	}
	elements, err := validateLabelTemplateElements(in.Kind, in.PaperSize, in.Orientation, in.Elements)
	if err != nil {
		return nil, err
	}
	backgroundKind, backgroundBuiltin, err := normalizeLabelTemplateBackground(in.Background)
	if err != nil {
		return nil, err
	}
	raw, err := marshalLabelTemplateElements(elements)
	if err != nil {
		return nil, err
	}
	t := &model.LabelTemplate{
		WorkspaceID:       workspaceID,
		Kind:              in.Kind,
		Name:              name,
		PaperSize:         in.PaperSize,
		Orientation:       in.Orientation,
		SchemaVersion:     labelTemplateSchemaVersion,
		Elements:          raw,
		BackgroundKind:    backgroundKind,
		BackgroundBuiltin: backgroundBuiltin,
		CreatedBy:         user.ID,
	}
	if err := s.store.CreateLabelTemplate(ctx, t); err != nil {
		if errors.Is(err, store.ErrNameConflict) {
			return nil, apperr.LabelTemplateNameExists
		}
		return nil, err
	}
	return s.labelTemplateView(t)
}

// UpdateLabelTemplate 修改标签模版。
func (s *Service) UpdateLabelTemplate(ctx context.Context, user *model.User, workspaceID, templateID int64, patch LabelTemplatePatch) (*LabelTemplateView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	t, err := s.labelTemplate(ctx, workspaceID, templateID)
	if err != nil {
		return nil, err
	}
	oldPaperSize := t.PaperSize
	oldOrientation := t.Orientation
	oldUploadKey := ""
	if t.BackgroundKind == model.LabelBackgroundUpload {
		oldUploadKey = t.BackgroundKey
	}
	if patch.Name != nil {
		name, err := validateLabelTemplateName(*patch.Name)
		if err != nil {
			return nil, err
		}
		t.Name = name
	}
	if patch.PaperSize != nil {
		t.PaperSize = *patch.PaperSize
	}
	if patch.Orientation != nil {
		t.Orientation = *patch.Orientation
	}
	canvasChanged := t.PaperSize != oldPaperSize || t.Orientation != oldOrientation
	backgroundKind := t.BackgroundKind
	if backgroundKind == "" {
		backgroundKind = model.LabelBackgroundNone
	}
	if patch.Background != nil {
		kind, builtin, err := normalizeLabelTemplateBackground(patch.Background)
		if err != nil {
			return nil, err
		}
		backgroundKind = kind
		t.BackgroundBuiltin = builtin
		if kind != model.LabelBackgroundUpload {
			t.BackgroundKey = ""
			t.BackgroundMime = ""
			t.BackgroundSize = 0
		}
	} else if backgroundKind == model.LabelBackgroundUpload && canvasChanged {
		return nil, apperr.LabelTemplateBgDimensions
	}
	t.BackgroundKind = backgroundKind

	elements, err := parseLabelTemplateElements(t.Elements)
	if err != nil {
		return nil, err
	}
	if patch.Elements != nil {
		elements = *patch.Elements
	}
	canonical, err := validateLabelTemplateElements(t.Kind, t.PaperSize, t.Orientation, elements)
	if err != nil {
		return nil, err
	}
	raw, err := marshalLabelTemplateElements(canonical)
	if err != nil {
		return nil, err
	}
	t.Elements = raw
	if err := s.store.SaveLabelTemplate(ctx, t); err != nil {
		if errors.Is(err, store.ErrNameConflict) {
			return nil, apperr.LabelTemplateNameExists
		}
		return nil, err
	}
	if oldUploadKey != "" && (backgroundKind != model.LabelBackgroundUpload || t.BackgroundKey != oldUploadKey) {
		if err := s.storage.Delete(ctx, oldUploadKey); err != nil {
			slog.Warn("删除旧标签背景失败", "key", oldUploadKey, "error", err)
		}
	}
	return s.labelTemplateView(t)
}

// DeleteLabelTemplate 删除标签模版。
func (s *Service) DeleteLabelTemplate(ctx context.Context, user *model.User, workspaceID, templateID int64) error {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return err
	}
	t, err := s.labelTemplate(ctx, workspaceID, templateID)
	if err != nil {
		return err
	}
	if err := s.store.DeleteLabelTemplate(ctx, workspaceID, templateID); err != nil {
		return err
	}
	if t.BackgroundKind == model.LabelBackgroundUpload && t.BackgroundKey != "" {
		if err := s.storage.Delete(ctx, t.BackgroundKey); err != nil {
			slog.Warn("删除标签背景失败", "key", t.BackgroundKey, "error", err)
		}
	}
	return nil
}

// UploadLabelTemplateBackground 上传/替换标签模版背景图。
func (s *Service) UploadLabelTemplateBackground(
	ctx context.Context,
	user *model.User,
	workspaceID, templateID int64,
	data []byte,
) (*LabelTemplateView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	t, err := s.labelTemplate(ctx, workspaceID, templateID)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, apperr.LabelTemplateBgInvalid
	}
	if len(data) > maxLabelBackgroundBytes {
		return nil, apperr.LabelTemplateBgTooLarge
	}
	mimeType, ext, ok := imageicon.Detect(data)
	if !ok {
		return nil, apperr.LabelTemplateBgInvalid
	}
	cfg, err := imageicon.DecodeConfig(data)
	if err != nil {
		return nil, apperr.LabelTemplateBgInvalid
	}
	canvasW, canvasH, ok := LabelTemplateCanvasSize(t.PaperSize, t.Orientation)
	if !ok {
		return nil, apperr.LabelTemplateInvalid
	}
	if cfg.Width != canvasW || cfg.Height != canvasH {
		return nil, apperr.LabelTemplateBgDimensions
	}
	key, err := imageicon.RandomKey("label-backgrounds", workspaceID, ext)
	if err != nil {
		return nil, err
	}
	if err := s.storage.Put(ctx, key, bytes.NewReader(data), int64(len(data)), mimeType); err != nil {
		return nil, err
	}
	oldKey := ""
	if t.BackgroundKind == model.LabelBackgroundUpload {
		oldKey = t.BackgroundKey
	}
	t.BackgroundKind = model.LabelBackgroundUpload
	t.BackgroundBuiltin = ""
	t.BackgroundKey = key
	t.BackgroundMime = mimeType
	t.BackgroundSize = int64(len(data))
	if err := s.store.SaveLabelTemplate(ctx, t); err != nil {
		_ = s.storage.Delete(context.WithoutCancel(ctx), key)
		return nil, err
	}
	if oldKey != "" && oldKey != key {
		if err := s.storage.Delete(ctx, oldKey); err != nil {
			slog.Warn("删除旧标签背景失败", "key", oldKey, "error", err)
		}
	}
	return s.labelTemplateView(t)
}

// LabelTemplateBackground 读取标签模版上传的背景图。
func (s *Service) LabelTemplateBackground(
	ctx context.Context,
	user *model.User,
	workspaceID, templateID int64,
) (*LabelTemplateBackgroundContent, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, false); err != nil {
		return nil, err
	}
	t, err := s.labelTemplate(ctx, workspaceID, templateID)
	if err != nil {
		return nil, err
	}
	if t.BackgroundKind != model.LabelBackgroundUpload || t.BackgroundKey == "" {
		return nil, apperr.LabelTemplateBgNotFound
	}
	reader, err := s.storage.Get(ctx, t.BackgroundKey)
	if err != nil {
		return nil, apperr.LabelTemplateBgNotFound
	}
	return &LabelTemplateBackgroundContent{
		Reader: reader,
		Mime:   t.BackgroundMime,
		Size:   t.BackgroundSize,
		ETag:   fmt.Sprintf("\"%d-%d-%d\"", t.ID, t.BackgroundSize, t.UpdatedAt.Unix()),
	}, nil
}

type defaultLabelStyle struct {
	background string
	itemName   string
	contName   string
}

var defaultLabelStyles = []defaultLabelStyle{
	{background: "parchment-scroll", itemName: "羊皮卷 · 物品标签", contName: "羊皮卷 · 容器标签"},
	{background: "astrolabe-seal", itemName: "星盘印记 · 物品标签", contName: "星盘印记 · 容器标签"},
	{background: "archive-index", itemName: "档案索引 · 物品标签", contName: "档案索引 · 容器标签"},
}

func landscapeLabelElements(kind string) []LabelTemplateElement {
	nameVar := "item.class_name"
	descVar := "item.class_description"
	if kind == model.LabelTemplateKindContainer {
		nameVar = "container.name"
		descVar = "container.description"
	}
	return []LabelTemplateElement{
		{ID: "qr-1", Type: elementTypeQR, X: 8, Y: 10, Size: 76},
		{ID: "name-1", Type: elementTypeText, Variable: nameVar, X: 92, Y: 8, Width: 124, Height: 36, Align: "left", FontSize: 22, Bold: true},
		{ID: "desc-1", Type: elementTypeText, Variable: descVar, X: 92, Y: 48, Width: 124, Height: 40, Align: "left", FontSize: 13},
	}
}

func portraitLabelElements(kind string) []LabelTemplateElement {
	nameVar := "item.class_name"
	descVar := "item.class_description"
	if kind == model.LabelTemplateKindContainer {
		nameVar = "container.name"
		descVar = "container.description"
	}
	return []LabelTemplateElement{
		{ID: "qr-1", Type: elementTypeQR, X: 12, Y: 8, Size: 72},
		{ID: "name-1", Type: elementTypeText, Variable: nameVar, X: 4, Y: 88, Width: 88, Height: 48, Align: "center", FontSize: 18, Bold: true},
		{ID: "desc-1", Type: elementTypeText, Variable: descVar, X: 4, Y: 142, Width: 88, Height: 60, Align: "center", FontSize: 12},
	}
}

// DefaultLabelTemplates 返回新建工作空间时写入的内置标签模版。
func DefaultLabelTemplates() []model.LabelTemplate {
	templates := make([]model.LabelTemplate, 0, len(defaultLabelStyles)*2+2)
	for _, style := range defaultLabelStyles {
		templates = append(templates,
			model.LabelTemplate{
				Kind:              model.LabelTemplateKindItem,
				Name:              style.itemName,
				PaperSize:         model.LabelPaperDeliQ1A,
				Orientation:       model.LabelOrientationLandscape,
				SchemaVersion:     labelTemplateSchemaVersion,
				BackgroundKind:    model.LabelBackgroundBuiltin,
				BackgroundBuiltin: style.background,
				CreatedBy:         0,
				Elements:          mustMarshalDefaultElements(landscapeLabelElements(model.LabelTemplateKindItem)),
			},
			model.LabelTemplate{
				Kind:              model.LabelTemplateKindContainer,
				Name:              style.contName,
				PaperSize:         model.LabelPaperDeliQ1A,
				Orientation:       model.LabelOrientationLandscape,
				SchemaVersion:     labelTemplateSchemaVersion,
				BackgroundKind:    model.LabelBackgroundBuiltin,
				BackgroundBuiltin: style.background,
				CreatedBy:         0,
				Elements:          mustMarshalDefaultElements(landscapeLabelElements(model.LabelTemplateKindContainer)),
			},
		)
	}
	for _, kind := range []string{model.LabelTemplateKindItem, model.LabelTemplateKindContainer} {
		name := "简约 · 物品标签"
		elements := portraitLabelElements(kind)
		if kind == model.LabelTemplateKindContainer {
			name = "简约 · 容器标签"
		}
		templates = append(templates, model.LabelTemplate{
			Kind:           kind,
			Name:           name,
			PaperSize:      model.LabelPaperDeliQ1A,
			Orientation:    model.LabelOrientationPortrait,
			SchemaVersion:  labelTemplateSchemaVersion,
			BackgroundKind: model.LabelBackgroundNone,
			CreatedBy:      0,
			Elements:       mustMarshalDefaultElements(elements),
		})
	}
	return templates
}

func mustMarshalDefaultElements(elements []LabelTemplateElement) string {
	raw, err := json.Marshal(elements)
	if err != nil {
		panic(err)
	}
	return string(raw)
}
