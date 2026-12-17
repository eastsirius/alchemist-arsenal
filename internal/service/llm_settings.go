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

	defaultLLMContextTokens = 131072
	minLLMContextTokens     = 4096
	maxLLMContextTokens     = 2000000
	minLLMOutputTokens      = 256
	maxLLMOutputTokens      = 1000000

	llmTemplateDeepSeek = "deepseek"
	llmTemplateCustom   = "custom"

	deepSeekBaseURL        = "https://api.deepseek.com"
	deepSeekModel          = "deepseek-flash"
	deepSeekVisionEnabled  = true
	deepSeekTimeoutSeconds = 60
	deepSeekMaxContext     = 1000000
	deepSeekMaxOutput      = 384000
)

// LLMSettingsView 是对外返回的大模型配置（密钥脱敏）。
type LLMSettingsView struct {
	Enabled          bool   `json:"enabled"`
	BaseURL          string `json:"base_url"`
	Model            string `json:"model"`
	VisionEnabled    bool   `json:"vision_enabled"`
	TimeoutSeconds   int    `json:"timeout_seconds"`
	MaxContextTokens int    `json:"max_context_tokens"`
	MaxOutputTokens  int    `json:"max_output_tokens"`
	ConfigTemplate   string `json:"config_template"`
	HasAPIKey        bool   `json:"has_api_key"`
	APIKeyHint       string `json:"api_key_hint"`
}

// LLMSettingsInput 是保存/测试大模型配置的请求体。
type LLMSettingsInput struct {
	Enabled          bool   `json:"enabled"`
	BaseURL          string `json:"base_url"`
	Model            string `json:"model"`
	VisionEnabled    bool   `json:"vision_enabled"`
	TimeoutSeconds   int    `json:"timeout_seconds"`
	MaxContextTokens int    `json:"max_context_tokens"`
	MaxOutputTokens  int    `json:"max_output_tokens"`
	ConfigTemplate   string `json:"config_template"`
	APIKey           string `json:"api_key"`
	ClearAPIKey      bool   `json:"clear_api_key"`
}

type llmTokenBudgets struct {
	ContextTokens    int
	MaxOutputTokens  int
	PartialMaxTokens int
	MergeMaxTokens   int
	SingleMaxTokens  int
	MaxInputTokens   int
}

func clampInt(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func normalizeLLMTemplate(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case llmTemplateDeepSeek:
		return llmTemplateDeepSeek
	default:
		return llmTemplateCustom
	}
}

func matchesDeepSeekPreset(baseURL, modelName string, vision bool, timeout, maxContext, maxOutput int) bool {
	return baseURL == deepSeekBaseURL &&
		modelName == deepSeekModel &&
		vision == deepSeekVisionEnabled &&
		timeout == deepSeekTimeoutSeconds &&
		maxContext == deepSeekMaxContext &&
		maxOutput == deepSeekMaxOutput
}

func normalizeLLMContextTokens(value int) (int, error) {
	if value == 0 {
		return defaultLLMContextTokens, nil
	}
	if value < minLLMContextTokens || value > maxLLMContextTokens {
		return 0, apperr.LLMSettingsInvalid
	}
	return value, nil
}

func normalizeLLMOutputTokens(value int) (int, error) {
	if value == 0 {
		return 0, nil
	}
	if value < minLLMOutputTokens || value > maxLLMOutputTokens {
		return 0, apperr.LLMSettingsInvalid
	}
	return value, nil
}

func validateLLMContextOutput(maxContext, maxOutput int) error {
	if maxOutput > 0 && (maxOutput >= maxContext || maxContext-maxOutput < 1024) {
		return apperr.LLMSettingsInvalid
	}
	return nil
}

func resolveLLMTokenBudgets(setting *model.LLMSetting) llmTokenBudgets {
	contextTokens := defaultLLMContextTokens
	maxOutputConfig := 0
	if setting != nil {
		if setting.MaxContextTokens > 0 {
			contextTokens = setting.MaxContextTokens
		}
		if setting.MaxOutputTokens > 0 {
			maxOutputConfig = setting.MaxOutputTokens
		}
	}
	maxOutput := maxOutputConfig
	if maxOutput == 0 {
		maxOutput = clampInt(contextTokens/8, 1024, 8192)
	}
	if maxOutput > contextTokens-512 {
		maxOutput = max(256, contextTokens-512)
	}
	margin := max(512, contextTokens/20)
	maxInput := contextTokens - maxOutput - margin
	if maxInput < 512 {
		maxInput = 512
	}
	partial := clampInt(maxOutput/2, 2048, 32768)
	if partial > maxOutput {
		partial = maxOutput
	}
	return llmTokenBudgets{
		ContextTokens:    contextTokens,
		MaxOutputTokens:  maxOutput,
		PartialMaxTokens: partial,
		MergeMaxTokens:   maxOutput,
		SingleMaxTokens:  maxOutput,
		MaxInputTokens:   maxInput,
	}
}

func smartDetailCharLimits(budgets llmTokenBudgets) (partialChars, mergeChars int) {
	partialChars = clampInt(budgets.PartialMaxTokens/2, 200, 800)
	mergeChars = clampInt(budgets.MergeMaxTokens/4, 400, 2500)
	return partialChars, mergeChars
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
		return LLMSettingsView{
			Enabled:          false,
			BaseURL:          deepSeekBaseURL,
			Model:            deepSeekModel,
			VisionEnabled:    deepSeekVisionEnabled,
			TimeoutSeconds:   deepSeekTimeoutSeconds,
			MaxContextTokens: deepSeekMaxContext,
			MaxOutputTokens:  deepSeekMaxOutput,
			ConfigTemplate:   llmTemplateDeepSeek,
			HasAPIKey:        false,
		}
	}
	timeout := setting.TimeoutSeconds
	if timeout <= 0 {
		timeout = defaultLLMTimeoutSeconds
	}
	maxContext := setting.MaxContextTokens
	if maxContext <= 0 {
		maxContext = defaultLLMContextTokens
	}
	template := normalizeLLMTemplate(setting.ConfigTemplate)
	return LLMSettingsView{
		Enabled:          setting.Enabled,
		BaseURL:          setting.BaseURL,
		Model:            setting.Model,
		VisionEnabled:    setting.VisionEnabled,
		TimeoutSeconds:   timeout,
		MaxContextTokens: maxContext,
		MaxOutputTokens:  setting.MaxOutputTokens,
		ConfigTemplate:   template,
		HasAPIKey:        setting.APIKeyCipher != "",
		APIKeyHint:       setting.APIKeyHint,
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
	maxContext, err := normalizeLLMContextTokens(in.MaxContextTokens)
	if err != nil {
		return nil, err
	}
	maxOutput, err := normalizeLLMOutputTokens(in.MaxOutputTokens)
	if err != nil {
		return nil, err
	}
	if err := validateLLMContextOutput(maxContext, maxOutput); err != nil {
		return nil, err
	}
	templateRaw := strings.ToLower(strings.TrimSpace(in.ConfigTemplate))
	if templateRaw == "" {
		if matchesDeepSeekPreset(baseURL, modelName, in.VisionEnabled, timeout, maxContext, maxOutput) {
			templateRaw = llmTemplateDeepSeek
		} else {
			templateRaw = llmTemplateCustom
		}
	} else if templateRaw != llmTemplateDeepSeek && templateRaw != llmTemplateCustom {
		return nil, apperr.LLMSettingsInvalid
	}
	if templateRaw == llmTemplateDeepSeek && !matchesDeepSeekPreset(baseURL, modelName, in.VisionEnabled, timeout, maxContext, maxOutput) {
		templateRaw = llmTemplateCustom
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
	setting.MaxContextTokens = maxContext
	setting.MaxOutputTokens = maxOutput
	setting.ConfigTemplate = templateRaw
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
	maxContext, err := normalizeLLMContextTokens(in.MaxContextTokens)
	if err != nil {
		return nil, err
	}
	maxOutput, err := normalizeLLMOutputTokens(in.MaxOutputTokens)
	if err != nil {
		return nil, err
	}
	if err := validateLLMContextOutput(maxContext, maxOutput); err != nil {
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
