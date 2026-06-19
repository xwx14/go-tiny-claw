package main

import (
	"context"
	"log"
	"os"

	"github.com/xwx14/go-tiny-claw/internal/engine"
	"github.com/xwx14/go-tiny-claw/internal/schema"
)

// ==========================================
// 1. 伪造的大模型 Provider
// ==========================================

// mockProvider 模拟 AI 大模型的响应，用于测试引擎的对话循环流程
type mockProvider struct {
	turn int // 记录当前是第几轮对话
}

// Generate 模拟大模型的响应策略：
//   - 第一轮：返回一个包含 bash 工具调用的消息，触发引擎执行 ls 命令
//   - 第二轮及以后：返回纯文本消息，表示任务完成，引擎收到无工具调用的响应后会结束循环
func (m *mockProvider) Generate(ctx context.Context, msgs []schema.Message, _ []schema.ToolDefinition) (*schema.Message, error) {
	m.turn++
	if m.turn == 1 {
		return &schema.Message{
			Role:    schema.RoleAssistant,
			Content: "让我来看看当前目录下有什么文件。",
			ToolCalls: []schema.ToolCall{
				{ID: "call_123", Name: "bash", Arguments: []byte(`{"command": "ls -la"}`)},
			},
		}, nil
	}

	return &schema.Message{
		Role:    schema.RoleAssistant,
		Content: "我看到了文件列表，里面包含 main.go，任务完成！",
	}, nil
}

// ==========================================
// 2. 伪造的 Tool Registry
// ==========================================

// mockRegistry 模拟工具注册中心，用于测试引擎的工具执行流程
type mockRegistry struct{}

// GetAvailableTools 返回可用的工具列表，当前 mock 实现返回空（不限制引擎）
func (m *mockRegistry) GetAvailableTools() []schema.ToolDefinition { return nil }

// Execute 模拟工具执行：忽略真实的工具调用参数，直接返回一段伪造的终端输出
// 这样可以在不依赖真实 bash 环境的情况下验证引擎的 tool call → tool result 闭环
func (m *mockRegistry) Execute(ctx context.Context, call schema.ToolCall) schema.ToolResult {
	return schema.ToolResult{
		ToolCallID: call.ID,
		Output:     "-rw-r--r--  1 user group  234 Oct 24 10:00 main.go\n",
		IsError:    false,
	}
}

// ==========================================
// 3. 组装运行
// ==========================================

func main() {
	// 获取当前工作目录，作为引擎的安全边界（WorkDir），防止意外操作系统文件
	workDir, _ := os.Getwd()

	// 构造 mock 组件：provider（模拟 AI 模型）和 registry（模拟工具执行器）
	p := &mockProvider{}
	r := &mockRegistry{}

	// 实例化核心引擎，传入依赖组件和工作目录
	eng := engine.NewAgentEngine(p, r, workDir)

	// 发起任务指令，引擎启动对话循环
	err := eng.Run(context.Background(), "帮我检查当前目录的文件")
	if err != nil {
		log.Fatalf("引擎崩溃: %v", err)
	}
}
