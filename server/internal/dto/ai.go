package dto

// ============ AI功能请求 ============

// AISummaryRequest 生成文章摘要请求
type AISummaryRequest struct {
	Content string `json:"content" binding:"required"` // 文章内容
}

// AIAISummaryRequest 生成AI摘要请求
type AIAISummaryRequest struct {
	Content string `json:"content" binding:"required"` // 文章内容
}

// AITitleRequest 生成标题请求
type AITitleRequest struct {
	Content string `json:"content" binding:"required"` // 文章内容
}

// ============ AI功能响应 ============

// AISummaryResponse 摘要生成响应
type AISummaryResponse struct {
	Summary string `json:"summary"` // 生成的摘要
}

// AIAISummaryResponse AI摘要生成响应
type AIAISummaryResponse struct {
	Summary string `json:"summary"` // 生成的AI摘要
}

// AITitleResponse 标题生成响应
type AITitleResponse struct {
	Title string `json:"title"` // 生成的标题
}

// AITestRequest 测试AI配置请求
type AITestRequest struct {
	BaseURL string `json:"base_url" binding:"required"`
	APIKey  string `json:"api_key" binding:"required"`
	Model   string `json:"model" binding:"required"`
}

// AgentStreamRequest Agent 写作流式生成请求
type AgentStreamRequest struct {
	Stage     string `json:"stage" binding:"required,oneof=outline draft"`
	Materials string `json:"materials" binding:"required"`
	Brief     string `json:"brief"`
	Outline   string `json:"outline"`
}

// AdminAgentInterpretRequest 管理端操作助手意图识别请求
type AdminAgentInterpretRequest struct {
	Message         string `json:"message" binding:"required,max=2000"`
	CurrentPage     string `json:"current_page" binding:"max=160"`
	ResearchContext string `json:"research_context" binding:"max=6000"`
}

// AdminAgentResearchRequest is intentionally small: the server only searches
// a fixed public search endpoint and never follows arbitrary result URLs.
type AdminAgentResearchRequest struct {
	Query string `json:"query" binding:"required,max=240"`
}

type AdminAgentResearchItem struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Snippet string `json:"snippet"`
}

type AdminAgentResearchResponse struct {
	Query   string                   `json:"query"`
	Results []AdminAgentResearchItem `json:"results"`
}

// AdminAgentAction 操作助手可被前端白名单映射的动作建议
type AdminAgentAction struct {
	Capability           string            `json:"capability"`
	Label                string            `json:"label"`
	Detail               string            `json:"detail"`
	Scope                string            `json:"scope"`
	RequiresConfirmation bool              `json:"requires_confirmation"`
	Extracted            map[string]string `json:"extracted,omitempty"`
}

// AdminAgentInterpretResponse 管理端操作助手结构化理解结果
type AdminAgentInterpretResponse struct {
	Intent        string           `json:"intent"`
	Summary       string           `json:"summary"`
	MissingFields []string         `json:"missing_fields,omitempty"`
	Action        AdminAgentAction `json:"action"`
}
