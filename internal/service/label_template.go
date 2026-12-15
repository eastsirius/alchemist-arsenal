package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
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
)

const (
	elementTypeText = "text"
	elementTypeQR   = "qrcode"
)

var itemTemplateVariables = map[string]struct{}{
	"item.uid":             {},
	"item.uid_short":       {},
	"item.class_name":      {},
	"item.remark":          {},
	"item.container_path":  {},
	"item.status":          {},
	"item.outbound_status": {},
	"item.created_at":      {},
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

// LabelTemplateView 是标签模版返回结构。
type LabelTemplateView struct {
	ID            int64                  `json:"id"`
	WorkspaceID   int64                  `json:"workspace_id"`
	Kind          string                 `json:"kind"`
	Name          string                 `json:"name"`
	PaperSize     string                 `json:"paper_size"`
	Orientation   string                 `json:"orientation"`
	SchemaVersion int                    `json:"schema_version"`
	Elements      []LabelTemplateElement `json:"elements"`
	CreatedBy     int64                  `json:"created_by"`
	CreatedAt     time.Time              `json:"created_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
}

// LabelTemplateInput 是创建标签模版的请求体。
type LabelTemplateInput struct {
	Kind        string                 `json:"kind"`
	Name        string                 `json:"name"`
	PaperSize   string                 `json:"paper_size"`
	Orientation string                 `json:"orientation"`
	Elements    []LabelTemplateElement `json:"elements"`
}

// LabelTemplatePatch 描述可修改的标签模版属性。
type LabelTemplatePatch struct {
	Name        *string                 `json:"name"`
	PaperSize   *string                 `json:"paper_size"`
	Orientation *string                 `json:"orientation"`
	Elements    *[]LabelTemplateElement `json:"elements"`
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
	return &LabelTemplateView{
		ID:            t.ID,
		WorkspaceID:   t.WorkspaceID,
		Kind:          t.Kind,
		Name:          t.Name,
		PaperSize:     t.PaperSize,
		Orientation:   t.Orientation,
		SchemaVersion: t.SchemaVersion,
		Elements:      elements,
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
	raw, err := marshalLabelTemplateElements(elements)
	if err != nil {
		return nil, err
	}
	t := &model.LabelTemplate{
		WorkspaceID:   workspaceID,
		Kind:          in.Kind,
		Name:          name,
		PaperSize:     in.PaperSize,
		Orientation:   in.Orientation,
		SchemaVersion: labelTemplateSchemaVersion,
		Elements:      raw,
		CreatedBy:     user.ID,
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
	return s.labelTemplateView(t)
}

// DeleteLabelTemplate 删除标签模版。
func (s *Service) DeleteLabelTemplate(ctx context.Context, user *model.User, workspaceID, templateID int64) error {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return err
	}
	if _, err := s.labelTemplate(ctx, workspaceID, templateID); err != nil {
		return err
	}
	return s.store.DeleteLabelTemplate(ctx, workspaceID, templateID)
}

// DefaultLabelTemplates 返回新建工作空间时写入的默认标签模版。
func DefaultLabelTemplates() []model.LabelTemplate {
	return []model.LabelTemplate{
		{
			Kind:          model.LabelTemplateKindItem,
			Name:          "默认物品标签",
			PaperSize:     model.LabelPaperDeliQ1A,
			Orientation:   model.LabelOrientationPortrait,
			SchemaVersion: labelTemplateSchemaVersion,
			CreatedBy:     0,
			Elements: mustMarshalDefaultElements([]LabelTemplateElement{
				{ID: "qr-1", Type: elementTypeQR, X: 18, Y: 10, Size: 60},
				{ID: "name-1", Type: elementTypeText, Variable: "item.class_name", X: 4, Y: 78, Width: 88, Height: 34, Align: "center", FontSize: 12, Bold: true},
				{ID: "remark-1", Type: elementTypeText, Variable: "item.remark", X: 4, Y: 116, Width: 88, Height: 26, Align: "center", FontSize: 9},
				{ID: "container-1", Type: elementTypeText, Variable: "item.container_path", X: 4, Y: 146, Width: 88, Height: 24, Align: "center", FontSize: 8},
				{ID: "uid-1", Type: elementTypeText, Variable: "item.uid_short", X: 4, Y: 212, Width: 88, Height: 14, Align: "center", FontSize: 7},
			}),
		},
		{
			Kind:          model.LabelTemplateKindContainer,
			Name:          "默认容器标签",
			PaperSize:     model.LabelPaperDeliQ1A,
			Orientation:   model.LabelOrientationPortrait,
			SchemaVersion: labelTemplateSchemaVersion,
			CreatedBy:     0,
			Elements: mustMarshalDefaultElements([]LabelTemplateElement{
				{ID: "qr-1", Type: elementTypeQR, X: 18, Y: 10, Size: 60},
				{ID: "name-1", Type: elementTypeText, Variable: "container.name", X: 4, Y: 78, Width: 88, Height: 34, Align: "center", FontSize: 12, Bold: true},
				{ID: "type-1", Type: elementTypeText, Variable: "container.type_name", X: 4, Y: 118, Width: 88, Height: 22, Align: "center", FontSize: 9},
				{ID: "path-1", Type: elementTypeText, Variable: "container.path", X: 4, Y: 146, Width: 88, Height: 44, Align: "center", FontSize: 8},
			}),
		},
	}
}

func mustMarshalDefaultElements(elements []LabelTemplateElement) string {
	raw, err := json.Marshal(elements)
	if err != nil {
		panic(err)
	}
	return string(raw)
}
