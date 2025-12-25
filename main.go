package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Configuration types
type Config struct {
	Servers []ServerConfig `json:"servers"`
}

type ServerConfig struct {
	Name    string   `json:"name"`
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

// MCP JSON-RPC types
type JSONRPCRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      int64       `json:"id"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

type JSONRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int64           `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *JSONRPCError   `json:"error,omitempty"`
}

type JSONRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// MCP types
type MCPInitializeResult struct {
	ProtocolVersion string         `json:"protocolVersion"`
	Capabilities    map[string]any `json:"capabilities"`
	ServerInfo      struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	} `json:"serverInfo"`
}

type MCPToolsListResult struct {
	Tools []MCPTool `json:"tools"`
}

type MCPTool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
}

type MCPCallToolParams struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

type MCPCallToolResult struct {
	Content []MCPContent `json:"content"`
	IsError bool         `json:"isError,omitempty"`
}

type MCPContent struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// Claude API types
type ClaudeRequest struct {
	Model     string          `json:"model"`
	MaxTokens int             `json:"max_tokens"`
	System    string          `json:"system,omitempty"`
	Messages  []ClaudeMessage `json:"messages"`
	Tools     []ClaudeTool    `json:"tools,omitempty"`
}

type ClaudeMessage struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

type ClaudeTextContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type ClaudeToolUseContent struct {
	Type  string         `json:"type"`
	ID    string         `json:"id"`
	Name  string         `json:"name"`
	Input map[string]any `json:"input"`
}

type ClaudeToolResultContent struct {
	Type      string `json:"type"`
	ToolUseID string `json:"tool_use_id"`
	Content   string `json:"content"`
}

type ClaudeTool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"input_schema"`
}

type ClaudeResponse struct {
	ID         string               `json:"id"`
	Type       string               `json:"type"`
	Role       string               `json:"role"`
	Content    []ClaudeContentBlock `json:"content"`
	StopReason string               `json:"stop_reason"`
	Usage      ClaudeUsage          `json:"usage"`
}

type ClaudeContentBlock struct {
	Type  string         `json:"type"`
	Text  string         `json:"text,omitempty"`
	ID    string         `json:"id,omitempty"`
	Name  string         `json:"name,omitempty"`
	Input map[string]any `json:"input,omitempty"`
}

type ClaudeUsage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// ToolCall represents a single tool invocation with its details
type ToolCall struct {
	Name      string         `json:"name"`
	Input     map[string]any `json:"input"`
	Output    string         `json:"output"`
	Duration  time.Duration  `json:"duration"`
	Timestamp time.Time      `json:"timestamp"`
}

// QueryMetrics tracks all metrics for a single query
type QueryMetrics struct {
	TotalDuration   time.Duration `json:"total_duration"`
	InputTokens     int           `json:"input_tokens"`
	OutputTokens    int           `json:"output_tokens"`
	TotalTokens     int           `json:"total_tokens"`
	APICallCount    int           `json:"api_call_count"`
	ToolCalls       []ToolCall    `json:"tool_calls"`
	GeneratedCode   []string      `json:"generated_code,omitempty"`
}

// MCPClient manages communication with a single MCP server
type MCPClient struct {
	name      string
	cmd       *exec.Cmd
	stdin     io.WriteCloser
	stdout    io.ReadCloser
	reader    *bufio.Reader
	mu        sync.Mutex
	requestID int64
	tools     []MCPTool
}

func NewMCPClient(name, command string, args []string) (*MCPClient, error) {
	cmd := exec.Command(command, args...)

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to get stdin pipe: %w", err)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to get stdout pipe: %w", err)
	}

	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start MCP server: %w", err)
	}

	client := &MCPClient{
		name:   name,
		cmd:    cmd,
		stdin:  stdin,
		stdout: stdout,
		reader: bufio.NewReader(stdout),
	}

	return client, nil
}

func (c *MCPClient) sendRequest(method string, params interface{}) (json.RawMessage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	id := atomic.AddInt64(&c.requestID, 1)

	req := JSONRPCRequest{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  params,
	}

	data, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	if _, err := c.stdin.Write(append(data, '\n')); err != nil {
		return nil, fmt.Errorf("failed to write request: %w", err)
	}

	line, err := c.reader.ReadBytes('\n')
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var resp JSONRPCResponse
	if err := json.Unmarshal(line, &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if resp.Error != nil {
		return nil, fmt.Errorf("RPC error %d: %s", resp.Error.Code, resp.Error.Message)
	}

	return resp.Result, nil
}

func (c *MCPClient) Initialize() error {
	params := map[string]interface{}{
		"protocolVersion": "2024-11-05",
		"capabilities":    map[string]interface{}{},
		"clientInfo": map[string]interface{}{
			"name":    "mcp-chat",
			"version": "1.0.0",
		},
	}

	result, err := c.sendRequest("initialize", params)
	if err != nil {
		return fmt.Errorf("initialize failed: %w", err)
	}

	var initResult MCPInitializeResult
	if err := json.Unmarshal(result, &initResult); err != nil {
		return fmt.Errorf("failed to parse initialize result: %w", err)
	}

	return nil
}

func (c *MCPClient) ListTools() ([]MCPTool, error) {
	result, err := c.sendRequest("tools/list", nil)
	if err != nil {
		return nil, fmt.Errorf("tools/list failed: %w", err)
	}

	var toolsResult MCPToolsListResult
	if err := json.Unmarshal(result, &toolsResult); err != nil {
		return nil, fmt.Errorf("failed to parse tools list: %w", err)
	}

	c.tools = toolsResult.Tools
	return toolsResult.Tools, nil
}

func (c *MCPClient) CallTool(name string, args map[string]any) (string, time.Duration, error) {
	start := time.Now()

	params := MCPCallToolParams{
		Name:      name,
		Arguments: args,
	}

	result, err := c.sendRequest("tools/call", params)
	duration := time.Since(start)

	if err != nil {
		return "", duration, fmt.Errorf("tools/call failed: %w", err)
	}

	var callResult MCPCallToolResult
	if err := json.Unmarshal(result, &callResult); err != nil {
		return "", duration, fmt.Errorf("failed to parse call result: %w", err)
	}

	var texts []string
	for _, content := range callResult.Content {
		if content.Type == "text" {
			texts = append(texts, content.Text)
		}
	}

	return strings.Join(texts, "\n"), duration, nil
}

func (c *MCPClient) Close() {
	c.stdin.Close()
	c.cmd.Process.Kill()
	c.cmd.Wait()
}

func (c *MCPClient) GetClaudeTools() []ClaudeTool {
	var tools []ClaudeTool
	for _, t := range c.tools {
		tools = append(tools, ClaudeTool{
			Name:        t.Name,
			Description: t.Description,
			InputSchema: t.InputSchema,
		})
	}
	return tools
}

// MultiMCPManager manages multiple MCP clients
type MultiMCPManager struct {
	clients map[string]*MCPClient
	mu      sync.RWMutex
}

func NewMultiMCPManager() *MultiMCPManager {
	return &MultiMCPManager{
		clients: make(map[string]*MCPClient),
	}
}

func (m *MultiMCPManager) AddClient(name string, client *MCPClient) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.clients[name] = client
}

func (m *MultiMCPManager) GetClients() map[string]*MCPClient {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.clients
}

func (m *MultiMCPManager) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, client := range m.clients {
		client.Close()
	}
}

// ClaudeClient for API calls
type ClaudeClient struct {
	apiKey       string
	client       *http.Client
	rateLimitMu  sync.Mutex
	lastAPICall  time.Time
	apiDelayMS   int
}

func NewClaudeClient(apiKey string, apiDelayMS int) *ClaudeClient {
	return &ClaudeClient{
		apiKey:     apiKey,
		client:     &http.Client{},
		apiDelayMS: apiDelayMS,
	}
}

func (c *ClaudeClient) Chat(messages []ClaudeMessage, tools []ClaudeTool, systemPrompt string) (*ClaudeResponse, error) {
	// Rate limiting - ensure minimum delay between API calls
	c.rateLimitMu.Lock()
	if c.apiDelayMS > 0 {
		elapsed := time.Since(c.lastAPICall)
		requiredDelay := time.Duration(c.apiDelayMS) * time.Millisecond
		if elapsed < requiredDelay {
			sleepTime := requiredDelay - elapsed
			fmt.Printf("    [Rate limit] Waiting %v...\n", sleepTime.Round(time.Millisecond))
			time.Sleep(sleepTime)
		}
	}
	c.lastAPICall = time.Now()
	c.rateLimitMu.Unlock()

	req := ClaudeRequest{
		Model:     "claude-sonnet-4-20250514",
		MaxTokens: 4096,
		System:    systemPrompt,
		Messages:  messages,
		Tools:     tools,
	}

	data, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", c.apiKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")

	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	var claudeResp ClaudeResponse
	if err := json.Unmarshal(body, &claudeResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &claudeResp, nil
}

// ServerSession handles a conversation with one MCP server
type ServerSession struct {
	name         string
	mcpClient    *MCPClient
	claudeClient *ClaudeClient
	messages     []ClaudeMessage
	tools        []ClaudeTool
	systemPrompt string
}

func NewServerSession(name string, mcpClient *MCPClient, claudeClient *ClaudeClient) *ServerSession {
	return &ServerSession{
		name:         name,
		mcpClient:    mcpClient,
		claudeClient: claudeClient,
		messages:     []ClaudeMessage{},
		tools:        mcpClient.GetClaudeTools(),
		systemPrompt: fmt.Sprintf(`You are a helpful data analyst assistant with access to an MCP server named "%s".
Use the available tools to explore and answer questions about the data.
Provide clear, concise analysis and explain your findings.
When showing results, format them nicely for readability.`, name),
	}
}

// extractGeneratedCode looks for Go code in tool inputs (for codemode)
func extractGeneratedCode(input map[string]any) string {
	// Check for 'code' field (codemode uses this)
	if code, ok := input["code"].(string); ok {
		return code
	}
	// Check for 'query' field with SQL
	if query, ok := input["query"].(string); ok {
		return query
	}
	// Check for 'sql' field
	if sql, ok := input["sql"].(string); ok {
		return sql
	}
	return ""
}

func (s *ServerSession) Query(question string) (string, *QueryMetrics, error) {
	startTime := time.Now()
	metrics := &QueryMetrics{
		ToolCalls:     []ToolCall{},
		GeneratedCode: []string{},
	}

	// Add user message
	userContent, _ := json.Marshal(question)
	s.messages = append(s.messages, ClaudeMessage{
		Role:    "user",
		Content: userContent,
	})

	var finalResponse strings.Builder

	// Chat loop - handle tool calls
	for {
		resp, err := s.claudeClient.Chat(s.messages, s.tools, s.systemPrompt)
		if err != nil {
			s.messages = s.messages[:len(s.messages)-1]
			return "", nil, err
		}

		// Track API call and tokens
		metrics.APICallCount++
		metrics.InputTokens += resp.Usage.InputTokens
		metrics.OutputTokens += resp.Usage.OutputTokens

		var assistantContent []interface{}
		var textOutput strings.Builder
		var toolCalls []ClaudeContentBlock

		for _, block := range resp.Content {
			switch block.Type {
			case "text":
				textOutput.WriteString(block.Text)
				assistantContent = append(assistantContent, ClaudeTextContent{
					Type: "text",
					Text: block.Text,
				})
			case "tool_use":
				toolCalls = append(toolCalls, block)
				assistantContent = append(assistantContent, ClaudeToolUseContent{
					Type:  "tool_use",
					ID:    block.ID,
					Name:  block.Name,
					Input: block.Input,
				})

				// Extract generated code if present
				if code := extractGeneratedCode(block.Input); code != "" {
					metrics.GeneratedCode = append(metrics.GeneratedCode, code)
				}
			}
		}

		contentJSON, _ := json.Marshal(assistantContent)
		s.messages = append(s.messages, ClaudeMessage{
			Role:    "assistant",
			Content: contentJSON,
		})

		if len(toolCalls) > 0 {
			var toolResults []interface{}

			for _, tc := range toolCalls {
				callStart := time.Now()
				result, duration, err := s.mcpClient.CallTool(tc.Name, tc.Input)
				if err != nil {
					result = fmt.Sprintf("Error: %v", err)
				}

				// Record tool call
				metrics.ToolCalls = append(metrics.ToolCalls, ToolCall{
					Name:      tc.Name,
					Input:     tc.Input,
					Output:    result,
					Duration:  duration,
					Timestamp: callStart,
				})

				toolResults = append(toolResults, ClaudeToolResultContent{
					Type:      "tool_result",
					ToolUseID: tc.ID,
					Content:   result,
				})
			}

			resultsJSON, _ := json.Marshal(toolResults)
			s.messages = append(s.messages, ClaudeMessage{
				Role:    "user",
				Content: resultsJSON,
			})
			continue
		}

		if textOutput.Len() > 0 {
			finalResponse.WriteString(textOutput.String())
		}
		break
	}

	metrics.TotalDuration = time.Since(startTime)
	metrics.TotalTokens = metrics.InputTokens + metrics.OutputTokens

	return finalResponse.String(), metrics, nil
}

// QueryResult holds the result from a single server
type QueryResult struct {
	ServerName string
	Response   string
	Metrics    *QueryMetrics
	Error      error
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func printBanner() {
	fmt.Println(`
╔═══════════════════════════════════════════════════════════════╗
║                     MCP Multi-Server Chat                      ║
║  Ask questions and get responses from multiple MCP servers     ║
╚═══════════════════════════════════════════════════════════════╝`)
}

func printMetrics(metrics *QueryMetrics, serverName string) {
	fmt.Println()
	fmt.Println("┌─────────────────────────────────────────────────────────────┐")
	fmt.Println("│                        METRICS                              │")
	fmt.Println("├─────────────────────────────────────────────────────────────┤")
	fmt.Printf("│ Total Time:      %-42s │\n", metrics.TotalDuration.Round(time.Millisecond))
	fmt.Printf("│ API Calls:       %-42d │\n", metrics.APICallCount)
	fmt.Printf("│ Input Tokens:    %-42d │\n", metrics.InputTokens)
	fmt.Printf("│ Output Tokens:   %-42d │\n", metrics.OutputTokens)
	fmt.Printf("│ Total Tokens:    %-42d │\n", metrics.TotalTokens)
	fmt.Printf("│ Tool Calls:      %-42d │\n", len(metrics.ToolCalls))
	fmt.Println("├─────────────────────────────────────────────────────────────┤")
	fmt.Println("│                    TOOL CALL PATH                           │")
	fmt.Println("├─────────────────────────────────────────────────────────────┤")

	for i, tc := range metrics.ToolCalls {
		arrow := "→"
		if i == len(metrics.ToolCalls)-1 {
			arrow = "⇒"
		}
		fmt.Printf("│ %s %-25s (%s) │\n", arrow, tc.Name, tc.Duration.Round(time.Millisecond))
	}

	if len(metrics.ToolCalls) == 0 {
		fmt.Println("│   (no tool calls)                                           │")
	}

	// Show generated code if present (for codemode)
	if len(metrics.GeneratedCode) > 0 {
		fmt.Println("├─────────────────────────────────────────────────────────────┤")
		fmt.Println("│                   GENERATED CODE/QUERIES                    │")
		fmt.Println("├─────────────────────────────────────────────────────────────┤")
		for i, code := range metrics.GeneratedCode {
			fmt.Printf("│ [%d] ", i+1)
			// Truncate long code for display
			lines := strings.Split(code, "\n")
			if len(lines) > 5 {
				for j := 0; j < 5; j++ {
					line := lines[j]
					if len(line) > 55 {
						line = line[:52] + "..."
					}
					if j == 0 {
						fmt.Printf("%-56s │\n", line)
					} else {
						fmt.Printf("│     %-56s │\n", line)
					}
				}
				fmt.Printf("│     ... (%d more lines)                                     │\n", len(lines)-5)
			} else {
				for j, line := range lines {
					if len(line) > 55 {
						line = line[:52] + "..."
					}
					if j == 0 {
						fmt.Printf("%-56s │\n", line)
					} else {
						fmt.Printf("│     %-56s │\n", line)
					}
				}
			}
		}
	}

	fmt.Println("└─────────────────────────────────────────────────────────────┘")
}

func main() {
	configPath := flag.String("config", "", "Path to config file (JSON)")
	dbPath := flag.String("db", "", "Path to SQLite database (for single server mode)")
	showMetrics := flag.Bool("metrics", true, "Show detailed metrics for each query")
	apiDelay := flag.Int("delay", 0, "Delay between API calls in milliseconds (for rate limiting)")
	sequential := flag.Bool("sequential", false, "Run servers sequentially instead of parallel")
	flag.Parse()

	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		fmt.Println("Error: ANTHROPIC_API_KEY environment variable is required")
		os.Exit(1)
	}

	printBanner()

	manager := NewMultiMCPManager()
	defer manager.Close()

	claudeClient := NewClaudeClient(apiKey, *apiDelay)

	// Load configuration
	if *configPath != "" {
		config, err := loadConfig(*configPath)
		if err != nil {
			fmt.Printf("Error loading config: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("\nLoading %d MCP server(s)...\n", len(config.Servers))

		for _, serverConf := range config.Servers {
			fmt.Printf("  Starting: %s... ", serverConf.Name)
			client, err := NewMCPClient(serverConf.Name, serverConf.Command, serverConf.Args)
			if err != nil {
				fmt.Printf("FAILED: %v\n", err)
				continue
			}

			if err := client.Initialize(); err != nil {
				fmt.Printf("FAILED to initialize: %v\n", err)
				client.Close()
				continue
			}

			if _, err := client.ListTools(); err != nil {
				fmt.Printf("FAILED to list tools: %v\n", err)
				client.Close()
				continue
			}

			manager.AddClient(serverConf.Name, client)
			fmt.Printf("OK (%d tools)\n", len(client.tools))
		}
	} else if *dbPath != "" {
		// Single SQLite server mode
		fmt.Printf("\nStarting SQLite MCP server for: %s\n", *dbPath)

		if _, err := os.Stat(*dbPath); os.IsNotExist(err) {
			fmt.Printf("Error: Database file not found: %s\n", *dbPath)
			os.Exit(1)
		}

		client, err := NewMCPClient("sqlite", "codemode-sqlite-mcp", []string{"--mode=stdio", "--db=" + *dbPath})
		if err != nil {
			fmt.Printf("Error starting MCP server: %v\n", err)
			os.Exit(1)
		}

		if err := client.Initialize(); err != nil {
			fmt.Printf("Error initializing: %v\n", err)
			os.Exit(1)
		}

		if _, err := client.ListTools(); err != nil {
			fmt.Printf("Error listing tools: %v\n", err)
			os.Exit(1)
		}

		manager.AddClient("sqlite", client)
		fmt.Printf("Connected! (%d tools available)\n", len(client.tools))
	} else {
		fmt.Println("\nUsage:")
		fmt.Println("  mcp-chat --db=<path-to-database.db>     # Single SQLite database")
		fmt.Println("  mcp-chat --config=<config.json>         # Multiple MCP servers")
		fmt.Println("\nFlags:")
		fmt.Println("  --metrics=true/false   Show detailed metrics (default: true)")
		fmt.Println("\nExample config.json:")
		fmt.Println(`{
  "servers": [
    {
      "name": "sales_db",
      "command": "codemode-sqlite-mcp",
      "args": ["--mode=stdio", "--db=./sales.db"]
    },
    {
      "name": "inventory_db",
      "command": "codemode-sqlite-mcp",
      "args": ["--mode=stdio", "--db=./inventory.db"]
    }
  ]
}`)
		os.Exit(1)
	}

	clients := manager.GetClients()
	if len(clients) == 0 {
		fmt.Println("\nNo MCP servers are running. Exiting.")
		os.Exit(1)
	}

	// Create sessions for each server
	sessions := make(map[string]*ServerSession)
	for name, client := range clients {
		sessions[name] = NewServerSession(name, client, claudeClient)
	}

	fmt.Printf("\n%d server(s) ready. Type your question (or 'exit' to quit)\n", len(sessions))
	fmt.Println(strings.Repeat("─", 65))

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("\nYou: ")
		input, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			}
			continue
		}

		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}
		if input == "exit" || input == "quit" {
			fmt.Println("Goodbye!")
			break
		}

		var allResults []QueryResult

		if *sequential {
			// Run servers sequentially to avoid rate limits
			fmt.Printf("\nQuerying %d server(s) sequentially...\n", len(sessions))
			for name, session := range sessions {
				fmt.Printf("\n  Processing: %s\n", name)
				response, metrics, err := session.Query(input)
				allResults = append(allResults, QueryResult{
					ServerName: name,
					Response:   response,
					Metrics:    metrics,
					Error:      err,
				})
			}
		} else {
			// Query all servers in parallel
			results := make(chan QueryResult, len(sessions))
			var wg sync.WaitGroup

			fmt.Printf("\nQuerying %d server(s) in parallel...\n", len(sessions))

			for name, session := range sessions {
				wg.Add(1)
				go func(name string, session *ServerSession) {
					defer wg.Done()
					response, metrics, err := session.Query(input)
					results <- QueryResult{
						ServerName: name,
						Response:   response,
						Metrics:    metrics,
						Error:      err,
					}
				}(name, session)
			}

			// Wait and collect results
			go func() {
				wg.Wait()
				close(results)
			}()

			// Collect results
			for result := range results {
				allResults = append(allResults, result)
			}
		}

		// Print results
		fmt.Println()
		for _, result := range allResults {

			fmt.Printf("╔══════════════════════════════════════════════════════════════╗\n")
			fmt.Printf("║ Server: %-53s ║\n", result.ServerName)
			fmt.Printf("╚══════════════════════════════════════════════════════════════╝\n")

			if result.Error != nil {
				fmt.Printf("Error: %v\n", result.Error)
			} else {
				fmt.Printf("%s\n", result.Response)

				// Show metrics if enabled
				if *showMetrics && result.Metrics != nil {
					printMetrics(result.Metrics, result.ServerName)
				}
			}
			fmt.Println()
		}

		// Print comparison summary
		if *showMetrics && len(allResults) > 1 {
			fmt.Println("╔══════════════════════════════════════════════════════════════╗")
			fmt.Println("║                    COMPARISON SUMMARY                        ║")
			fmt.Println("╠══════════════════════════════════════════════════════════════╣")
			fmt.Printf("║ %-28s │ %8s │ %7s │ %5s │ %5s ║\n", "Server", "Time", "Tokens", "APIs", "Tools")
			fmt.Println("╠══════════════════════════════════════════════════════════════╣")

			for _, r := range allResults {
				if r.Metrics != nil {
					name := r.ServerName
					if len(name) > 28 {
						name = name[:25] + "..."
					}
					fmt.Printf("║ %-28s │ %8s │ %7d │ %5d │ %5d ║\n",
						name,
						r.Metrics.TotalDuration.Round(time.Millisecond*100),
						r.Metrics.TotalTokens,
						r.Metrics.APICallCount,
						len(r.Metrics.ToolCalls))
				}
			}
			fmt.Println("╚══════════════════════════════════════════════════════════════╝")
		}
	}
}
