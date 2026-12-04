package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type Client struct {
	httpClient *http.Client
	baseURL    string
	apiKey     string
	model      string
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatCompletionRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
}

type chatCompletionResponse struct {
	Choices []chatChoice `json:"choices"`
}

type chatChoice struct {
	Message chatMessage `json:"message"`
}

func NewClient() (*Client, error) {
	// 1. 从环境变量读取三个配置
	apiKey := os.Getenv("LLM_API_KEY")
	baseURL := os.Getenv("LLM_BASE_URL")
	model := os.Getenv("LLM_MODEL")

	// 2. 检查配置是否完整
	if apiKey == "" || baseURL == "" || model == "" {
		return nil, fmt.Errorf("LLM configuration is incomplete")
	}

	// 3. 创建http client
	httpClient := &http.Client{
		Timeout: 60 * time.Second,
	}

	// 4. 创建并返回 Client
	return &Client{
		httpClient: httpClient,
		baseURL:    baseURL,
		apiKey:     apiKey,
		model:      model,
	}, nil
}

func (c *Client) Call(ctx context.Context, message string) (string, error) {
	// 构造请求，组装请求体
	req := chatCompletionRequest{
		Model: c.model,
		Messages: []chatMessage{
			{
				Role:    "user",
				Content: message,
			},
		},
	}

	// 把组装好的请求结构序列化为 JSON 字节，作为发给 LLM 平台的请求体
	body, err := json.Marshal(req)
	if err != nil {
		return "", err
	}

	// 拼接成完整的URL。TrimRight 保证 baseURL 末尾即使有斜杠，也不会拼出双斜杠。
	url := strings.TrimRight(c.baseURL, "/") + "/chat/completions"
	// bytes.NewReader 把 []byte 包装成 io.Reader，
	// 因为 NewRequestWithContext 要求请求体是流式接口而非字节切片。
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		url,
		bytes.NewReader(body),
	)
	if err != nil {
		return "", err
	}

	// 给请求加上请求头，1. 身份凭证 2. 内容格式
	request.Header.Set("Authorization", "Bearer "+c.apiKey)
	request.Header.Set("Content-Type", "application/json")

	// Do 才会真正发出请求，并阻塞等待响应。
	// 用户断开或超时会让它提前返回错误，不会白等。
	resp, err := c.httpClient.Do(request)
	if err != nil {
		return "", err
	}
	// 必须关闭响应体，否则底层 TCP 连接不会归还连接池，请求多了会耗尽连接。
	// 用 defer 保证无论从哪条 return 路径退出，都会执行到这一行。
	defer resp.Body.Close()

	// Body 是流式接口，必须读完才能得到完整响应。
	// 注意这是「响应体」——平台回给我们的；前面的 body 是「请求体」——我们发给平台的。
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	// 到这里说明网络层是通的，但平台可能拒绝请求（如密钥无效、限流）。
	// 把平台返回的原文拼进错误，方便排查。
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("LLM API error: %s", responseBody)
	}

	// Unmarshal 需要指针，因为它要写入 result。
	// 传值的话，它只会修改副本，result 仍是零值。
	var result chatCompletionResponse
	err = json.Unmarshal(responseBody, &result)
	if err != nil {
		return "", err
	}

	// Choices 是数组，理论上可能为空。
	// 先检查长度再取 [0]，否则会索引越界 panic。
	if len(result.Choices) == 0 {
		return "", fmt.Errorf("LLM returned no choices")
	}

	// 只取第一条。模型可能返回空内容（如被内容过滤）。
	content := result.Choices[0].Message.Content
	if content == "" {
		return "", fmt.Errorf("LLM returned empty content")
	}

	// 成功时 error 必须返回 nil，调用方据此判断。
	return content, nil
}
