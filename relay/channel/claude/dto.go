package claude

import "one-api/dto"

type ClaudeMetadata struct {
	UserId string `json:"user_id"`
}

type ClaudeMediaMessage struct {
	Type        string               `json:"type"`
	Text        string               `json:"text,omitempty"`
	Source      *ClaudeMessageSource `json:"source,omitempty"`
	Usage       *ClaudeUsage         `json:"usage,omitempty"`
	StopReason  *string              `json:"stop_reason,omitempty"`
	PartialJson string               `json:"partial_json,omitempty"`
	// tool_calls
	Id        string `json:"id,omitempty"`
	Name      string `json:"name,omitempty"`
	Input     any    `json:"input,omitempty"`
	Content   string `json:"content,omitempty"`
	ToolUseId string `json:"tool_use_id,omitempty"`
}

type ClaudeMessageSource struct {
	Type      string `json:"type"`
	MediaType string `json:"media_type"`
	Data      string `json:"data"`
}

type ClaudeMessage struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type Tool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	InputSchema map[string]interface{} `json:"input_schema"`
}

type InputSchema struct {
	Type       string `json:"type"`
	Properties any    `json:"properties,omitempty"`
	Required   any    `json:"required,omitempty"`
}

type ClaudeRequest struct {
	Model             string          `json:"model"`
	Prompt            string          `json:"prompt,omitempty"`
	System            string          `json:"system,omitempty"`
	Messages          []ClaudeMessage `json:"messages,omitempty"`
	MaxTokens         uint            `json:"max_tokens,omitempty"`
	MaxTokensToSample uint            `json:"max_tokens_to_sample,omitempty"`
	StopSequences     []string        `json:"stop_sequences,omitempty"`
	Temperature       *float64        `json:"temperature,omitempty"`
	TopP              float64         `json:"top_p,omitempty"`
	TopK              int             `json:"top_k,omitempty"`
	//ClaudeMetadata    `json:"metadata,omitempty"`
	Stream     bool   `json:"stream,omitempty"`
	Tools      []Tool `json:"tools,omitempty"`
	ToolChoice any    `json:"tool_choice,omitempty"`
}

type ClaudeError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

type ClaudeResponse struct {
	Id           string               `json:"id"`
	Type         string               `json:"type"`
	Content      []ClaudeMediaMessage `json:"content"`
	Completion   string               `json:"completion"`
	StopReason   string               `json:"stop_reason"`
	Model        string               `json:"model"`
	Error        ClaudeError          `json:"error"`
	Usage        ClaudeUsage          `json:"usage"`
	Index        int                  `json:"index"` // stream only
	ContentBlock *ClaudeMediaMessage  `json:"content_block"`
	Delta        *ClaudeMediaMessage  `json:"delta"`   // stream only
	Message      *ClaudeResponse      `json:"message"` // stream only: message_start
}

type ClaudeUsage struct {
	InputTokens              int `json:"input_tokens"`
	OutputTokens             int `json:"output_tokens"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens,omitempty"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens,omitempty"`
}

// ApplyInputUsage 逐字段合并输入与缓存用量，输入 tokens 包含缓存部分；
// 部分兼容上游在 message_start 只给估算值，真实用量放在 message_delta，因此两处都会调用，未携带的字段保留已有值
func (u *ClaudeUsage) ApplyInputUsage(usage *dto.Usage) {
	details := &usage.PromptTokensDetails
	inputTokens := usage.PromptTokens - details.CachedTokens - details.CachedCreationTokens
	if u.InputTokens > 0 {
		inputTokens = u.InputTokens
	}
	if u.CacheReadInputTokens > 0 {
		details.CachedTokens = u.CacheReadInputTokens
	}
	if u.CacheCreationInputTokens > 0 {
		details.CachedCreationTokens = u.CacheCreationInputTokens
	}
	usage.PromptTokens = inputTokens + details.CachedTokens + details.CachedCreationTokens
}
