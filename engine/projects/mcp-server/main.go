package mcpServer

import (
	"mcp-creator/engine/files"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const onnxRuntimeVersion = "1.30.0" // must be compatible with the onnxruntime dependency version
const chunk_overlap = 5
const num_special_tokens = 2
const reciprocalRankConstant = 60
const maxSearchQueryBytes = 4096

func Now() int64 {
	return time.Now().UnixNano()
}

type Server struct {
	// config
	Status      StatusType
	Path        string
	Model       string
	Port        int
	LANPassword string
	dbPath      string
	tools       []Tool

	// runtime
	OnStatusChange func(StatusType, StatusType)
	statusMu       *sync.Mutex
	httpRuntime    *httpServerRuntime
	mcpHandler     *mcpHandlerState
	files          *files.Files
}

type httpServerRuntime struct {
	mu        sync.Mutex
	use       sync.RWMutex
	server    *http.Server
	listener  net.Listener
	serveDone chan struct{}
	runner    *modelRunner
	vectorDB  *vectorDB
}

type mcpHandlerState struct {
	mu      sync.RWMutex
	handler *mcp.StreamableHTTPHandler
}

// mcp server tool: search
type searchInput struct {
	Query string `json:"query" jsonschema:"The query to search for."`
	TopK  int    `json:"top_k,omitempty" jsonschema:"The maximum number of matching chunks to return."`
}

type searchOutput struct { // output (ordered list of results)
	Results []searchItem `json:"results" jsonschema:"The matching document chunks."`
}

type searchItem struct {
	ChunkID  int64    `json:"chunk_id"`
	Filepath string   `json:"filepath"`
	Text     string   `json:"text"`
	Score    float64  `json:"score"`
	Distance *float64 `json:"distance,omitempty"`
}

// mcp server tool: get chunk
type getChunkInput struct {
	Filepath string `json:"filepath" jsonschema:"The source filepath from the search result."`
	ChunkID  int64  `json:"chunk_id" jsonschema:"The chunk ID returned by the search tool."`
	Shift    int32  `json:"shift" jsonschema:"The number of chunks to move forward or backward."`
}

type getChunkResult struct {
	ChunkID  int64  `json:"chunk_id"`
	Filepath string `json:"filepath"`
	Text     string `json:"text"`
}
