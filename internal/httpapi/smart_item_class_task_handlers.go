package httpapi

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
	"gitee.com/eastsirius/alchemist-arsenal/internal/service"
)

const (
	maxSmartTaskUploadBody = 128 * 1024 * 1024
	maxSmartTaskImageBytes = 64 * 1024 * 1024
	maxSmartTaskImages     = 4
	maxSmartTaskTextBytes  = 64 * 1024
)

type smartTaskErrorView struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	MessageKey string `json:"message_key,omitempty"`
}

type smartTaskView struct {
	TaskID    string                             `json:"task_id"`
	Status    string                             `json:"status"`
	Stage     string                             `json:"stage"`
	Progress  service.SmartItemClassTaskProgress `json:"progress"`
	Result    *service.SmartItemClassParseResult `json:"result,omitempty"`
	Error     *smartTaskErrorView                `json:"error,omitempty"`
	CreatedAt time.Time                          `json:"created_at"`
	UpdatedAt time.Time                          `json:"updated_at"`
}

func (h *Handler) smartTaskView(c *gin.Context, snapshot *service.SmartItemClassTaskSnapshot) smartTaskView {
	view := smartTaskView{
		TaskID:    snapshot.ID,
		Status:    snapshot.Status,
		Stage:     snapshot.Stage,
		Progress:  snapshot.Progress,
		Result:    snapshot.Result,
		CreatedAt: snapshot.CreatedAt,
		UpdatedAt: snapshot.UpdatedAt,
	}
	if snapshot.Err != nil {
		e := apperr.From(snapshot.Err)
		view.Error = &smartTaskErrorView{
			Code:       e.Code,
			Message:    h.i18n.T(locale(c), e.Key),
			MessageKey: e.Key,
		}
	}
	return view
}

func (h *Handler) createSmartItemClassTask(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxSmartTaskUploadBody)
	root := filepath.Join(h.cfg.DataDir, "tmp", "smart-parse")
	if err := os.MkdirAll(root, 0o700); err != nil {
		h.abort(c, err)
		return
	}
	uploadDir, err := os.MkdirTemp(root, "upload-")
	if err != nil {
		h.abort(c, err)
		return
	}
	submitted := false
	defer func() {
		if !submitted {
			_ = os.RemoveAll(uploadDir)
		}
	}()

	reader, err := c.Request.MultipartReader()
	if err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	text := ""
	images := make([]service.SmartItemClassTaskImage, 0, maxSmartTaskImages)
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				h.abort(c, apperr.SmartItemClassImageTooLarge)
				return
			}
			h.abort(c, apperr.InvalidRequest)
			return
		}
		name := part.FormName()
		switch name {
		case "text":
			raw, readErr := io.ReadAll(io.LimitReader(part, maxSmartTaskTextBytes+1))
			_ = part.Close()
			if readErr != nil {
				var maxErr *http.MaxBytesError
				if errors.As(readErr, &maxErr) {
					h.abort(c, apperr.SmartItemClassImageTooLarge)
					return
				}
				h.abort(c, apperr.InvalidRequest)
				return
			}
			if len(raw) > maxSmartTaskTextBytes {
				h.abort(c, apperr.SmartItemClassTextTooLong)
				return
			}
			text = string(raw)
		case "images":
			if len(images) >= maxSmartTaskImages {
				_ = part.Close()
				h.abort(c, apperr.SmartItemClassImageTooMany)
				return
			}
			filename := part.FileName()
			path := filepath.Join(uploadDir, fmt.Sprintf("%d.img", len(images)))
			file, createErr := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
			if createErr != nil {
				_ = part.Close()
				h.abort(c, createErr)
				return
			}
			written, copyErr := io.Copy(file, io.LimitReader(part, maxSmartTaskImageBytes+1))
			closeErr := file.Close()
			_ = part.Close()
			if copyErr != nil {
				var maxErr *http.MaxBytesError
				if errors.As(copyErr, &maxErr) {
					h.abort(c, apperr.SmartItemClassImageTooLarge)
					return
				}
				h.abort(c, apperr.InvalidRequest)
				return
			}
			if closeErr != nil {
				h.abort(c, closeErr)
				return
			}
			if written == 0 {
				h.abort(c, apperr.SmartItemClassImageTypeInvalid)
				return
			}
			if written > maxSmartTaskImageBytes {
				h.abort(c, apperr.SmartItemClassImageTooLarge)
				return
			}
			images = append(images, service.SmartItemClassTaskImage{
				Filename: filename,
				Path:     path,
			})
		default:
			_ = part.Close()
		}
	}

	snapshot, err := h.svc.SubmitSmartItemClassTask(c.Request.Context(), currentUser(c), wsID, service.SmartItemClassTaskInput{
		Text:      text,
		UploadDir: uploadDir,
		Images:    images,
	})
	if err != nil {
		h.abort(c, err)
		return
	}
	submitted = true
	c.JSON(http.StatusAccepted, h.smartTaskView(c, snapshot))
}

func (h *Handler) getSmartItemClassTask(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	snapshot, err := h.svc.SmartItemClassTaskStatus(c.Request.Context(), currentUser(c), wsID, c.Param("taskId"))
	if err != nil {
		h.abort(c, err)
		return
	}
	c.JSON(http.StatusOK, h.smartTaskView(c, snapshot))
}

func (h *Handler) cancelSmartItemClassTask(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	snapshot, err := h.svc.CancelSmartItemClassTask(c.Request.Context(), currentUser(c), wsID, c.Param("taskId"))
	if err != nil {
		h.abort(c, err)
		return
	}
	c.JSON(http.StatusOK, h.smartTaskView(c, snapshot))
}
