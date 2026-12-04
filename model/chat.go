package model

// 请求体
type ChatRequest struct {
	SessionID string `json:"session_id"`
	Message   string `json:"message"`
}

// 响应体
type ChatResponse struct {
	SessionID string `json:"session_id"`
	Reply     string `json:"reply"`
	Status    string `json:"status"`
}
