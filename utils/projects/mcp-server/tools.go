package mcpServer

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Tool holds a closure that knows how to register itself onto an *mcp.Server.
type Tool struct {
	Name        string
	Description string
	Register    func(s *mcp.Server)
}

// NewTool captures the generic types TIn and TOut inside a closure
// so different tools can be stored in the same []Tool slice.
func NewTool[TIn any, TOut any](
	name string,
	description string,
	handler func(context.Context, *mcp.CallToolRequest, TIn) (TOut, error),
) Tool {
	definition := &mcp.Tool{
		Name:        name,
		Description: description,
	}
	return Tool{
		Name:        definition.Name,
		Description: definition.Description,
		Register: func(s *mcp.Server) {
			mcp.AddTool(s, definition, func(ctx context.Context, req *mcp.CallToolRequest, in TIn) (*mcp.CallToolResult, TOut, error) {
				out, err := handler(ctx, req, in)
				return nil, out, err
			})
		},
	}
}

func (s *Server) defaultTools() []Tool {
	return []Tool{
		NewTool("search", "Search indexed document chunks for a query.", s.searchTool),
		NewTool("get-adjacent-chunk", "Get a chunk near a specified chunk from the same file.", s.getAdjacentChunkTool),
	}
}

// CreateMcpServer builds and registers an MCP server, then replaces the active handler.
func (s *Server) CreateMcpServer(name string, tools []Tool) {
	tools = append([]Tool(nil), tools...)
	mcpServer := mcp.NewServer(&mcp.Implementation{
		Name:        name,
		Title:       name,
		Description: describeMCPServer(name, tools),
	}, nil)

	for _, t := range tools {
		if t.Register != nil {
			t.Register(mcpServer)
		}
	}

	handler := mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		return mcpServer
	}, nil)

	state := s.mcpHandler
	if state == nil {
		state = &mcpHandlerState{}
		s.mcpHandler = state
	}
	state.mu.Lock()
	s.tools = tools
	state.handler = handler
	state.mu.Unlock()
}

func describeMCPServer(name string, tools []Tool) string {
	var description strings.Builder
	fmt.Fprintf(&description, "# '%q' MCP server\nData retrieval server.\nGenerated using %s\n\n## Tools\n", name, "github.com/Nawab-AS/mcp-creator")
	for _, tool := range tools {
		fmt.Fprintf(&description, "### %s\n%s\n\n", tool.Name, tool.Description)
	}
	return description.String()
}

func (s *Server) lockRuntime() (*httpServerRuntime, func(), error) {
	runtime := s.httpRuntime
	if runtime == nil {
		return nil, nil, fmt.Errorf("server runtime is not initialized")
	}
	runtime.use.RLock()
	if runtime.runner == nil || runtime.vectorDB == nil {
		runtime.use.RUnlock()
		return nil, nil, fmt.Errorf("server is not running")
	}
	return runtime, runtime.use.RUnlock, nil
}

func (s *Server) searchTool(ctx context.Context, _ *mcp.CallToolRequest, input searchInput) (searchOutput, error) {
	query := strings.TrimSpace(input.Query)
	if query == "" {
		return searchOutput{}, fmt.Errorf("query must not be empty")
	}
	if input.TopK == 0 {
		input.TopK = 5
	}
	if input.TopK < 1 || input.TopK > 100 {
		return searchOutput{}, fmt.Errorf("top_k must be between 1 and 100")
	}
	if err := ctx.Err(); err != nil {
		return searchOutput{}, err
	}

	runtime, unlock, err := s.lockRuntime()
	if err != nil {
		return searchOutput{}, err
	}
	defer unlock()

	embedding, err := runtime.runner.EmbedSingle(query)
	if err != nil {
		return searchOutput{}, fmt.Errorf("embed search query: %w", err)
	}
	rows, err := runtime.vectorDB.HybridSearch(embedding, input.TopK)
	if err != nil {
		return searchOutput{}, fmt.Errorf("search indexed chunks: %w", err)
	}

	results := make([]searchItem, len(rows))
	for index, row := range rows {
		results[index] = searchItem{
			ChunkID:  row.ChunkID,
			Filepath: row.Filepath,
			Text:     row.Text,
			Distance: row.Distance,
		}
	}
	return searchOutput{Results: results}, nil
}

func (s *Server) getAdjacentChunkTool(ctx context.Context, _ *mcp.CallToolRequest, input getChunkInput) (getChunkResult, error) {
	if strings.TrimSpace(input.Filepath) == "" {
		return getChunkResult{}, fmt.Errorf("filepath must not be empty")
	}
	if input.ChunkID < 1 {
		return getChunkResult{}, fmt.Errorf("chunk_id must be positive")
	}
	if err := ctx.Err(); err != nil {
		return getChunkResult{}, err
	}
	runtime, unlock, err := s.lockRuntime()
	if err != nil {
		return getChunkResult{}, err
	}
	defer unlock()

	row, err := runtime.vectorDB.GetAdjacentChunk(input.Filepath, input.ChunkID, input.Shift)
	if err != nil {
		return getChunkResult{}, err
	}
	return getChunkResult{
		ChunkID:  row.ChunkID,
		Filepath: row.Filepath,
		Text:     row.Text,
	}, nil
}
