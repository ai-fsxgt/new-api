package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"one-api/common"
	relaymodel "one-api/dto"
	"one-api/model"
	"strconv"
	"strings"
	"sync"
	"time"
)

// disable & notify
func DisableChannel(channelId int, channelName string, reason string, groupExpression string) {
	updated := model.UpdateChannelStatusById(channelId, common.ChannelStatusAutoDisabled, reason)
	if !updated {
		return
	}
	subject := fmt.Sprintf("通道「%s」（#%d）已被禁用", channelName, channelId)
	content := fmt.Sprintf("通道「%s」（#%d）已被禁用，原因：%s", channelName, channelId, reason)
	sendChannelStatusNotification(subject, content, groupExpression)
}

func EnableChannel(channelId int) {
	model.UpdateChannelStatusById(channelId, common.ChannelStatusEnabled, "")
}

const (
	upstreamTokenReenableWindowSeconds = 10 * 60
	upstreamTokenReenableMaxTimes      = 3
)

var upstreamTokenReenableLimiter common.InMemoryRateLimiter

// 串行化搜索与启用，避免并发 401 同时看到停用状态而重复启用、重复计数
var upstreamTokenReenableMutex sync.Mutex

type upstreamTokenReenableSetting struct {
	BaseURL     string `json:"base_url"`
	UserID      int    `json:"user_id"`
	AccessToken string `json:"access_token"`
	Match       string `json:"match"`
}

// ReenableUpstreamToken 在上游 new-api 系统中重新启用渠道密钥对应的令牌；渠道未配置 token_reenable 或错误信息不含 match 关键词时 matched 为 false
func ReenableUpstreamToken(channel *model.Channel, errMessage string, groupExpression string) (matched bool, err error) {
	var setting struct {
		TokenReenable *upstreamTokenReenableSetting `json:"token_reenable"`
	}
	if channel.Setting == "" {
		return false, nil
	}
	if err := json.Unmarshal([]byte(channel.Setting), &setting); err != nil {
		return false, fmt.Errorf("解析渠道设置失败: %w", err)
	}
	cfg := setting.TokenReenable
	if cfg == nil {
		return false, nil
	}
	if cfg.Match == "" {
		return false, fmt.Errorf("token_reenable 未配置 match 关键词")
	}
	if !strings.Contains(errMessage, cfg.Match) {
		return false, nil
	}
	upstreamTokenReenableMutex.Lock()
	defer upstreamTokenReenableMutex.Unlock()

	key := strings.TrimSpace(channel.Key)
	baseURL := strings.TrimRight(cfg.BaseURL, "/")
	searchURL := fmt.Sprintf("%s/api/token/search?keyword=&token=%s&p=1&size=10", baseURL, url.QueryEscape(key))
	data, err := callUpstreamTokenAPI(channel, cfg, http.MethodGet, searchURL, "")
	if err != nil {
		return true, fmt.Errorf("搜索上游令牌失败: %w", err)
	}
	var searchData struct {
		Items []struct {
			Id      int    `json:"id"`
			KeyHint string `json:"key_hint"`
			Status  int    `json:"status"`
		} `json:"items"`
	}
	if err := json.Unmarshal(data, &searchData); err != nil {
		return true, fmt.Errorf("解析上游令牌搜索结果失败: %w", err)
	}
	for _, item := range searchData.Items {
		if item.KeyHint == "" || !strings.HasSuffix(key, item.KeyHint) {
			continue
		}
		if item.Status == common.TokenStatusEnabled {
			return true, nil
		}
		upstreamTokenReenableLimiter.Init(common.RateLimitKeyExpirationDuration)
		channelKey := strconv.Itoa(channel.Id)
		if !upstreamTokenReenableLimiter.Request(channelKey, upstreamTokenReenableMaxTimes, upstreamTokenReenableWindowSeconds) {
			// 超限期间每个窗口只通知一次，避免渠道未被禁用时持续刷屏
			if upstreamTokenReenableLimiter.Request("notify:"+channelKey, 1, upstreamTokenReenableWindowSeconds) {
				subject := fmt.Sprintf("通道「%s」（#%d）已停止自动启用上游令牌", channel.Name, channel.Id)
				content := fmt.Sprintf("通道「%s」（#%d）%d 分钟内已自动启用上游令牌 %d 次，已停止自动启用，请排查违规内容来源", channel.Name, channel.Id, upstreamTokenReenableWindowSeconds/60, upstreamTokenReenableMaxTimes)
				sendChannelStatusNotification(subject, content, groupExpression)
			}
			return true, fmt.Errorf("%d 分钟内自动启用次数已达上限 %d 次", upstreamTokenReenableWindowSeconds/60, upstreamTokenReenableMaxTimes)
		}
		body := fmt.Sprintf(`{"id":%d,"status":%d}`, item.Id, common.TokenStatusEnabled)
		if _, err := callUpstreamTokenAPI(channel, cfg, http.MethodPut, baseURL+"/api/token/?status_only=true", body); err != nil {
			return true, fmt.Errorf("启用上游令牌 #%d 失败: %w", item.Id, err)
		}
		subject := fmt.Sprintf("通道「%s」（#%d）上游令牌已自动重新启用", channel.Name, channel.Id)
		content := fmt.Sprintf("通道「%s」（#%d）的上游令牌 #%d（原状态 %d）已自动重新启用", channel.Name, channel.Id, item.Id, item.Status)
		sendChannelStatusNotification(subject, content, groupExpression)
		return true, nil
	}
	return true, fmt.Errorf("上游未找到与渠道密钥匹配的令牌")
}

func callUpstreamTokenAPI(channel *model.Channel, cfg *upstreamTokenReenableSetting, method string, apiURL string, body string) (json.RawMessage, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, apiURL, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("new-api-user", strconv.Itoa(cfg.UserID))
	req.Header.Set("Authorization", "Bearer "+cfg.AccessToken)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := GetHttpClientWithProxy(channel.GetProxyURL()).Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status=%d body=%s", resp.StatusCode, string(respBody))
	}
	var result struct {
		Success bool            `json:"success"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, err
	}
	if !result.Success {
		return nil, fmt.Errorf("%s", result.Message)
	}
	return result.Data, nil
}

func sendChannelStatusNotification(subject string, content string, groupExpression string) {
	if err := common.SendConfiguredEmailNotification(subject, content, groupExpression); err != nil {
		common.SysError(fmt.Sprintf("failed to send email: %s", err.Error()))
	}
	if err := common.SendConfiguredFeishuNotification(subject, content, groupExpression); err != nil {
		common.SysError(fmt.Sprintf("failed to send feishu notification: %s", err.Error()))
	}
	if err := common.SendConfiguredDingTalkNotification(subject, content, groupExpression); err != nil {
		common.SysError(fmt.Sprintf("failed to send dingtalk notification: %s", err.Error()))
	}
}

// ShouldDisableChannel 根据错误信息判断是否应自动禁用通道
func ShouldDisableChannel(channelType int, err *relaymodel.OpenAIErrorWithStatusCode) bool {
	if !common.AutomaticDisableChannelEnabled {
		return false
	}
	if err == nil {
		return false
	}
	if err.LocalError {
		return false
	}
	// 客户端中断连接导致的写入失败不应作为“渠道异常”
	if common.IsClientDisconnectMessage(err.Error.Message) {
		return false
	}
	// 网关/代理层的转发失败（例如 connection refused / reset before headers）通常不是渠道自身问题
	if common.IsUpstreamTransportFailureMessage(err.Error.Message) {
		return false
	}
	// 服务器异常类错误（5xx）直接判定为禁用，避免问题渠道持续被选中
	// 超时（504/524）通常为暂时性网络/边缘问题，保持不禁用，仅交给重试策略
	if err.StatusCode/100 == 5 {
		if err.StatusCode == http.StatusGatewayTimeout || err.StatusCode == 524 {
			return false
		}
		return true
	}
	if err.StatusCode == http.StatusUnauthorized {
		return true
	}
	if err.StatusCode == http.StatusForbidden {
		switch channelType {
		case common.ChannelTypeGemini:
			return true
		case common.ChannelTypeCodex:
			// Codex 403 通常表示账号被封或权限不足,应自动禁用
			return true
		case common.ChannelTypeClaudeCode:
			// Codex 403 通常表示账号被封或权限不足,应自动禁用
			return true
		}
	}
	// 429 通常是限流，可重试但不应直接禁用；但 Codex/Team 等场景可能出现 usage_limit_reached，
	// 该错误通常在一段时间内持续存在（直到 resets_at），适合自动禁用以避免反复被选中。
	if err.StatusCode == http.StatusTooManyRequests {
		// 429 往往会在一段时间内持续出现（账号/会话级限流），启用自动禁用避免反复被选中
		if channelType == common.ChannelTypeClaudeCode {
			return true
		}
		if channelType == common.ChannelTypeCodex {
			return true
		}
		if strings.EqualFold(strings.TrimSpace(err.Error.Type), "usage_limit_reached") {
			return true
		}
		codeStr := strings.TrimSpace(fmt.Sprint(err.Error.Code))
		if strings.EqualFold(codeStr, "usage_limit_reached") {
			return true
		}
	}
	// 402 codex 表示工作空间已被停用
	if err.StatusCode == http.StatusPaymentRequired {
		if channelType == common.ChannelTypeCodex {
			return true
		}
	}
	switch err.Error.Code {
	case "invalid_api_key":
		return true
	case "account_deactivated":
		return true
	case "billing_not_active":
		return true
	case "deactivated_workspace":
		return true
	}
	switch err.Error.Type {
	case "insufficient_quota":
		return true
	case "insufficient_user_quota":
		return true
	// https://docs.anthropic.com/claude/reference/errors
	case "authentication_error":
		return true
	case "permission_error":
		return true
	case "forbidden":
		return true
	}
	if strings.HasPrefix(err.Error.Message, "Your credit balance is too low") { // anthropic
		return true
	} else if strings.HasPrefix(err.Error.Message, "This organization has been disabled.") {
		return true
	} else if strings.HasPrefix(err.Error.Message, "You exceeded your current quota") {
		return true
	} else if strings.HasPrefix(err.Error.Message, "Permission denied") {
		return true
	}

	if strings.Contains(err.Error.Message, "The security token included in the request is invalid") { // anthropic
		return true
	} else if strings.Contains(err.Error.Message, "Operation not allowed") {
		return true
	} else if strings.Contains(err.Error.Message, "Your account is not authorized") {
		return true
	}

	return false
}

func ShouldEnableChannel(err error, openaiWithStatusErr *relaymodel.OpenAIErrorWithStatusCode, status int) bool {
	if !common.AutomaticEnableChannelEnabled {
		return false
	}
	if err != nil {
		return false
	}
	if openaiWithStatusErr != nil {
		return false
	}
	if status != common.ChannelStatusAutoDisabled {
		return false
	}
	return true
}
