package service

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
	"gitee.com/eastsirius/alchemist-arsenal/internal/model"
	"gitee.com/eastsirius/alchemist-arsenal/internal/store"
)

const (
	defaultLLMTimeoutSeconds = 60
	minLLMTimeoutSeconds     = 5
	maxLLMTimeoutSeconds     = 300
	maxLLMBaseURLLength      = 512
	maxLLMModelLength        = 128
	maxLLMAPIKeyLength       = 4096
)

// LLMSettingsView 是对外返回的大模型配置（密钥脱敏）。
type LLMSettingsView struct {
	Enabled        bool   `json:"enabled"`
	BaseURL        string `json:"base_url"`
	Model          string `json:"model"`
	VisionEnabled  bool   `json:"vision_enabled"`
	TimeoutSeconds int    `json:"timeout_seconds"`
	HasAPIKey      bool   `json:"has_api_key"`
	APIKeyHint     string `json:"api_key_hint"`
}

// LLMSettingsInput 是保存/测试大模型配置的请求体。
type LLMSettingsInput struct {
	Enabled        bool   `json:"enabled"`
	BaseURL        string `json:"base_url"`
	Model          string `json:"model"`
	VisionEnabled  bool   `json:"vision_enabled"`
	TimeoutSeconds int    `json:"timeout_seconds"`
	APIKey         string `json:"api_key"`
	ClearAPIKey    bool   `json:"clear_api_key"`
}

// LLMTestResult 是测试连接结果。
type LLMTestResult struct {
	OK        bool   `json:"ok"`
	LatencyMS int64  `json:"latency_ms"`
	Model     string `json:"model"`
}

func requirePlatformAdmin(user *model.User) error {
	if user == nil || !user.IsPlatformAdmin {
		return apperr.NotAdmin
	}
	return nil
}

func normalizeLLMBaseURL(raw string) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", nil
	}
	if utf8.RuneCountInString(value) > maxLLMBaseURLLength {
		return "", apperr.LLMSettingsInvalid
	}
	parsed, err := url.Parse(value)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil {
		return "", apperr.LLMSettingsInvalid
	}
	return strings.TrimRight(value, "/"), nil
}

func normalizeLLMTimeout(seconds int) (int, error) {
	if seconds == 0 {
		return defaultLLMTimeoutSeconds, nil
	}
	if seconds < minLLMTimeoutSeconds || seconds > maxLLMTimeoutSeconds {
		return 0, apperr.LLMSettingsInvalid
	}
	return seconds, nil
}

func apiKeyHint(key string) string {
	runes := []rune(strings.TrimSpace(key))
	if len(runes) <= 4 {
		return "••••"
	}
	return "••••" + string(runes[len(runes)-4:])
}

func secretKeyPath(dataDir string) string {
	return filepath.Join(dataDir, "secret.key")
}

func loadOrCreateSecretKey(dataDir string) ([]byte, error) {
	path := secretKeyPath(dataDir)
	if data, err := os.ReadFile(path); err == nil {
		if len(data) != 32 {
			return nil, errors.New("invalid secret key length")
		}
		return data, nil
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return nil, err
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if os.IsExist(err) {
			data, readErr := os.ReadFile(path)
			if readErr != nil {
				return nil, readErr
			}
			if len(data) != 32 {
				return nil, errors.New("invalid secret key length")
			}
			return data, nil
		}
		return nil, err
	}
	if _, err := file.Write(key); err != nil {
		_ = file.Close()
		_ = os.Remove(path)
		return nil, err
	}
	if err := file.Close(); err != nil {
		return nil, err
	}
	return key, nil
}

func encryptSecret(dataDir, plaintext string) (string, error) {
	key, err := loadOrCreateSecretKey(dataDir)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

func decryptSecret(dataDir, encoded string) (string, error) {
	if encoded == "" {
		return "", nil
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	key, err := loadOrCreateSecretKey(dataDir)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := gcm.NonceSize()
	if len(raw) < nonceSize {
		return "", errors.New("invalid ciphertext")
	}
	plain, err := gcm.Open(nil, raw[:nonceSize], raw[nonceSize:], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func (s *Service) loadLLMSetting(ctx context.Context) (*model.LLMSetting, error) {
	setting, err := s.store.LLMSetting(ctx)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return setting, nil
}

func llmSettingView(setting *model.LLMSetting) LLMSettingsView {
	if setting == nil {
		return LLMSettingsView{TimeoutSeconds: defaultLLMTimeoutSeconds}
	}
	timeout := setting.TimeoutSeconds
	if timeout <= 0 {
		timeout = defaultLLMTimeoutSeconds
	}
	return LLMSettingsView{
		Enabled:        setting.Enabled,
		BaseURL:        setting.BaseURL,
		Model:          setting.Model,
		VisionEnabled:  setting.VisionEnabled,
		TimeoutSeconds: timeout,
		HasAPIKey:      setting.APIKeyCipher != "",
		APIKeyHint:     setting.APIKeyHint,
	}
}

// LLMSettings 读取全局大模型配置（仅平台管理员）。
func (s *Service) LLMSettings(ctx context.Context, user *model.User) (*LLMSettingsView, error) {
	if err := requirePlatformAdmin(user); err != nil {
		return nil, err
	}
	setting, err := s.loadLLMSetting(ctx)
	if err != nil {
		return nil, err
	}
	view := llmSettingView(setting)
	return &view, nil
}

// UpdateLLMSettings 保存全局大模型配置（仅平台管理员）。
func (s *Service) UpdateLLMSettings(ctx context.Context, user *model.User, in LLMSettingsInput) (*LLMSettingsView, error) {
	if err := requirePlatformAdmin(user); err != nil {
		return nil, err
	}
	baseURL, err := normalizeLLMBaseURL(in.BaseURL)
	if err != nil {
		return nil, err
	}
	modelName := strings.TrimSpace(in.Model)
	if utf8.RuneCountInString(modelName) > maxLLMModelLength {
		return nil, apperr.LLMSettingsInvalid
	}
	timeout, err := normalizeLLMTimeout(in.TimeoutSeconds)
	if err != nil {
		return nil, err
	}

	existing, err := s.loadLLMSetting(ctx)
	if err != nil {
		return nil, err
	}
	setting := &model.LLMSetting{ID: 1}
	if existing != nil {
		*setting = *existing
	}

	apiKey := strings.TrimSpace(in.APIKey)
	if utf8.RuneCountInString(apiKey) > maxLLMAPIKeyLength {
		return nil, apperr.LLMSettingsInvalid
	}
	if in.ClearAPIKey {
		setting.APIKeyCipher = ""
		setting.APIKeyHint = ""
	} else if apiKey != "" {
		cipherText, err := encryptSecret(s.cfg.DataDir, apiKey)
		if err != nil {
			return nil, err
		}
		setting.APIKeyCipher = cipherText
		setting.APIKeyHint = apiKeyHint(apiKey)
	}

	if in.Enabled {
		if baseURL == "" || modelName == "" || setting.APIKeyCipher == "" {
			return nil, apperr.LLMSettingsInvalid
		}
	}

	setting.Enabled = in.Enabled
	setting.BaseURL = baseURL
	setting.Model = modelName
	setting.VisionEnabled = in.VisionEnabled
	setting.TimeoutSeconds = timeout
	setting.UpdatedBy = user.ID
	setting.UpdatedAt = time.Now().UTC()
	if err := s.store.SaveLLMSetting(ctx, setting); err != nil {
		return nil, err
	}
	view := llmSettingView(setting)
	return &view, nil
}

// TestLLMSettings 测试大模型连接（不保存配置）。
func (s *Service) TestLLMSettings(ctx context.Context, user *model.User, in LLMSettingsInput) (*LLMTestResult, error) {
	if err := requirePlatformAdmin(user); err != nil {
		return nil, err
	}
	baseURL, err := normalizeLLMBaseURL(in.BaseURL)
	if err != nil {
		return nil, err
	}
	modelName := strings.TrimSpace(in.Model)
	if baseURL == "" || modelName == "" || utf8.RuneCountInString(modelName) > maxLLMModelLength {
		return nil, apperr.LLMSettingsInvalid
	}
	timeout, err := normalizeLLMTimeout(in.TimeoutSeconds)
	if err != nil {
		return nil, err
	}
	apiKey := strings.TrimSpace(in.APIKey)
	if utf8.RuneCountInString(apiKey) > maxLLMAPIKeyLength {
		return nil, apperr.LLMSettingsInvalid
	}
	if apiKey == "" {
		if in.ClearAPIKey {
			return nil, apperr.LLMSettingsInvalid
		}
		existing, err := s.loadLLMSetting(ctx)
		if err != nil {
			return nil, err
		}
		if existing == nil || existing.APIKeyCipher == "" {
			return nil, apperr.LLMSettingsInvalid
		}
		apiKey, err = decryptSecret(s.cfg.DataDir, existing.APIKeyCipher)
		if err != nil {
			return nil, apperr.LLMSettingsInvalid
		}
	}

	started := time.Now()
	_, err = s.chatCompletion(ctx, llmChatRequestOptions{
		BaseURL:        baseURL,
		APIKey:         apiKey,
		Model:          modelName,
		TimeoutSeconds: timeout,
		SystemPrompt:   "你是连接测试助手。",
		UserText:       "请只回复：OK",
		Temperature:    0,
		MaxTokens:      16,
	})
	if err != nil {
		return nil, err
	}
	return &LLMTestResult{
		OK:        true,
		LatencyMS: time.Since(started).Milliseconds(),
		Model:     modelName,
	}, nil
}

// SmartAddEnabled 返回智能添加是否可用（用于公开信息中的功能开关）。
func (s *Service) SmartAddEnabled(ctx context.Context) (bool, error) {
	setting, err := s.loadLLMSetting(ctx)
	if err != nil {
		return false, err
	}
	if setting == nil {
		return false, nil
	}
	return setting.Enabled &&
		strings.TrimSpace(setting.BaseURL) != "" &&
		strings.TrimSpace(setting.Model) != "" &&
		setting.APIKeyCipher != "", nil
}

func (s *Service) activeLLMSetting(ctx context.Context) (*model.LLMSetting, string, error) {
	setting, err := s.loadLLMSetting(ctx)
	if err != nil {
		return nil, "", err
	}
	if setting == nil || !setting.Enabled ||
		strings.TrimSpace(setting.BaseURL) == "" ||
		strings.TrimSpace(setting.Model) == "" ||
		setting.APIKeyCipher == "" {
		return nil, "", apperr.LLMNotConfigured
	}
	apiKey, err := decryptSecret(s.cfg.DataDir, setting.APIKeyCipher)
	if err != nil {
		return nil, "", apperr.LLMNotConfigured
	}
	return setting, apiKey, nil
}
