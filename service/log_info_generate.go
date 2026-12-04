package service

import (
	"github.com/gin-gonic/gin"
	"one-api/common"
	"one-api/dto"
	"one-api/model"
	relaycommon "one-api/relay/common"
	"time"
)

func GenerateTextOtherInfo(ctx *gin.Context, relayInfo *relaycommon.RelayInfo, modelRatio, groupRatio, completionRatio, modelPrice float64) map[string]interface{} {
	other := make(map[string]interface{})
	other["model_ratio"] = modelRatio
	other["group_ratio"] = groupRatio
	other["completion_ratio"] = completionRatio
	other["model_price"] = modelPrice
	other["frt"] = float64(relayInfo.FirstResponseTime.UnixMilli() - relayInfo.StartTime.UnixMilli())
	adminInfo := make(map[string]interface{})
	adminInfo["use_channel"] = ctx.GetStringSlice("use_channel")
	other["admin_info"] = adminInfo
	return other
}

func GenerateWssOtherInfo(ctx *gin.Context, relayInfo *relaycommon.RelayInfo, usage *dto.RealtimeUsage, modelRatio, groupRatio, completionRatio, audioRatio, audioCompletionRatio, modelPrice float64) map[string]interface{} {
	info := GenerateTextOtherInfo(ctx, relayInfo, modelRatio, groupRatio, completionRatio, modelPrice)
	info["ws"] = true
	info["audio_input"] = usage.InputTokenDetails.AudioTokens
	info["audio_output"] = usage.OutputTokenDetails.AudioTokens
	info["text_input"] = usage.InputTokenDetails.TextTokens
	info["text_output"] = usage.OutputTokenDetails.TextTokens
	info["audio_ratio"] = audioRatio
	info["audio_completion_ratio"] = audioCompletionRatio
	return info
}

func GenerateAudioOtherInfo(ctx *gin.Context, relayInfo *relaycommon.RelayInfo, usage *dto.Usage, modelRatio, groupRatio, completionRatio, audioRatio, audioCompletionRatio, modelPrice float64) map[string]interface{} {
	info := GenerateTextOtherInfo(ctx, relayInfo, modelRatio, groupRatio, completionRatio, modelPrice)
	info["audio"] = true
	info["audio_input"] = usage.PromptTokensDetails.AudioTokens
	info["audio_output"] = usage.CompletionTokenDetails.AudioTokens
	info["text_input"] = usage.PromptTokensDetails.TextTokens
	info["text_output"] = usage.CompletionTokenDetails.TextTokens
	info["audio_ratio"] = audioRatio
	info["audio_completion_ratio"] = audioCompletionRatio
	return info
}

// RecordRelayErrorLog 记录一次失败的渠道调用；local 表示请求参数、余额等本地错误，不计入可用性统计
func RecordRelayErrorLog(c *gin.Context, channelId int, modelName string, attemptStart time.Time,
	err *dto.OpenAIErrorWithStatusCode, final bool, local bool) {
	if c.Request.Context().Err() != nil || common.IsClientDisconnectMessage(err.Error.Message) {
		return
	}
	// 非最终失败对客户端不可见，详细信息只保留给管理员
	content := err.Error.Message
	if !final {
		content = "渠道调用失败，已重试其他渠道"
	}
	other := map[string]interface{}{
		"status_code": err.StatusCode,
		"error_type":  err.Error.Type,
		"final":       final,
		"local":       local,
		"admin_info": map[string]interface{}{
			"error_message": err.Error.Message,
		},
	}
	model.RecordErrorLog(c.GetInt("id"), channelId, modelName, c.GetString("token_name"), c.GetInt("token_id"),
		c.GetString("group"), int(time.Since(attemptStart).Seconds()), content, other)
}
