package mcpServer

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"mcp-creator/engine/files"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

func CreateServer(name, path, model string, port int, LANPassword string, files *files.Files, onStatusChange func(StatusType, StatusType)) (*Server, error) {
	if files == nil {
		return nil, fmt.Errorf("file manager is not initialized")
	}
	server := &Server{
		// config
		Status:      StatusOffline,
		Path:        path,
		Model:       model,
		Port:        port,
		LANPassword: LANPassword,
		dbPath:      files.ProjectDBPath(path),

		// runtime
		OnStatusChange: onStatusChange,
		statusMu:       &sync.Mutex{},
		httpRuntime:    &httpServerRuntime{},
		mcpHandler:     &mcpHandlerState{},
		files:          files,
	}

	server.CreateMcpServer(name, server.defaultTools())
	return server, nil
}

func (s *Server) serveMCP(w http.ResponseWriter, r *http.Request) {
	if !s.authorizedLANRequest(r) {
		w.Header().Set("WWW-Authenticate", "Bearer")
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	state := s.mcpHandler
	if state == nil {
		http.Error(w, "MCP server is unavailable", http.StatusServiceUnavailable)
		return
	}
	state.mu.RLock()
	handler := state.handler
	state.mu.RUnlock()

	if handler == nil {
		http.Error(w, "MCP server is unavailable", http.StatusServiceUnavailable)
		return
	}
	handler.ServeHTTP(w, r)
}

func (s *Server) LANListenerAddress() string {
	if s.LANPassword != "" {
		return fmt.Sprintf("0.0.0.0:%d", s.Port)
	}
	return fmt.Sprintf("127.0.0.1:%d", s.Port)
}

func (s *Server) authorizedLANRequest(r *http.Request) bool {
	if isLoopbackRemoteAddr(r.RemoteAddr) {
		return true
	}
	if s.LANPassword == "" {
		return false
	}
	fields := strings.Fields(r.Header.Get("Authorization"))
	return len(fields) == 2 && strings.EqualFold(fields[0], "Bearer") && subtle.ConstantTimeCompare([]byte(fields[1]), []byte(s.LANPassword)) == 1
}

func isLoopbackRemoteAddr(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = strings.Trim(remoteAddr, "[]")
	}
	address := net.ParseIP(host)
	return address != nil && address.IsLoopback()
}

func (s *Server) SetStatus(status StatusType) {
	s.statusMu.Lock()
	defer s.statusMu.Unlock()

	oldStatus := s.Status
	if oldStatus == status {
		return
	}
	s.Status = status
	if s.OnStatusChange != nil {
		s.OnStatusChange(oldStatus, status)
	}
}

func (s *Server) Start() error {
	if s.httpRuntime == nil {
		return fmt.Errorf("HTTP server runtime is not initialized")
	}
	if s.files == nil {
		return fmt.Errorf("file manager is not initialized")
	}
	if s.Port < 1 || s.Port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535")
	}

	runtime := s.httpRuntime
	runtime.mu.Lock()
	defer runtime.mu.Unlock()
	if runtime.server != nil {
		return fmt.Errorf("HTTP server is already running")
	}

	s.SetStatus(StatusStarting)
	address := s.LANListenerAddress()
	listener, err := net.Listen("tcp", address)
	if err != nil {
		s.SetStatus(StatusError)
		return fmt.Errorf("failed to listen on %s: %w", address, err)
	}

	runner, err := createRunner(s.Model, s.files)
	if err != nil {
		listener.Close()
		s.SetStatus(StatusError)
		return fmt.Errorf("failed to load model runner: %w", err)
	}
	database, err := NewVectorDB(s.dbPath, runner.outputSize)
	if err != nil {
		runner.Close()
		listener.Close()
		s.SetStatus(StatusError)
		return fmt.Errorf("failed to open project vector database: %w", err)
	}

	server := &http.Server{
		Addr:    address,
		Handler: http.HandlerFunc(s.serveMCP),
	}
	done := make(chan struct{})
	runtime.use.Lock()
	runtime.runner = runner
	runtime.vectorDB = database
	runtime.use.Unlock()
	runtime.server = server
	runtime.listener = listener
	runtime.serveDone = done

	s.SetStatus(StatusOnline)
	go func() {
		defer close(done)
		err := server.Serve(listener)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("MCP HTTP server stopped unexpectedly: %v", err)
			s.SetStatus(StatusError)
		} else {
			s.SetStatus(StatusOffline)
		}
	}()
	return nil
}

func (s *Server) Stop() error {
	if s.httpRuntime == nil {
		return nil
	}
	runtime := s.httpRuntime
	runtime.mu.Lock()
	defer runtime.mu.Unlock()
	server := runtime.server
	listener := runtime.listener
	done := runtime.serveDone
	if server == nil && listener == nil {
		runtime.use.RLock()
		resourcesLoaded := runtime.runner != nil || runtime.vectorDB != nil
		runtime.use.RUnlock()
		if !resourcesLoaded {
			return nil
		}
	}

	s.SetStatus(StatusStopping)
	var stopErr error
	if server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err := server.Shutdown(ctx)
		cancel()
		if err != nil {
			if closeErr := server.Close(); closeErr != nil {
				stopErr = fmt.Errorf("shutdown HTTP server: %v; force close: %w", err, closeErr)
			}
		}
	} else if listener != nil {
		if err := listener.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			stopErr = fmt.Errorf("close HTTP listener: %w", err)
		}
	}
	if done != nil {
		<-done
	}

	runtime.use.Lock()
	if runtime.runner != nil {
		runtime.runner.Close()
		runtime.runner = nil
	}
	if runtime.vectorDB != nil {
		if err := runtime.vectorDB.Close(); err != nil && stopErr == nil {
			stopErr = fmt.Errorf("close project vector database: %w", err)
		}
		runtime.vectorDB = nil
	}
	runtime.use.Unlock()

	runtime.server = nil
	runtime.listener = nil
	runtime.serveDone = nil
	s.SetStatus(StatusOffline)
	return stopErr
}

type indexedFile struct {
	content    []byte
	hash       string
	modifiedAt int64
}

func (s *Server) withResources(operation func(*modelRunner, *vectorDB) error) error {
	if s.httpRuntime == nil {
		return fmt.Errorf("HTTP server runtime is not initialized")
	}
	runtime := s.httpRuntime
	runtime.mu.Lock()
	defer runtime.mu.Unlock()
	runtime.use.Lock()
	defer runtime.use.Unlock()

	if runtime.runner != nil && runtime.vectorDB != nil {
		return operation(runtime.runner, runtime.vectorDB)
	}

	runner, err := createRunner(s.Model, s.files)
	if err != nil {
		return fmt.Errorf("load model runner: %w", err)
	}
	defer runner.Close()

	database, err := NewVectorDB(s.dbPath, runner.outputSize)
	if err != nil {
		return fmt.Errorf("open project vector database: %w", err)
	}
	defer database.Close()

	return operation(runner, database)
}

func (s *Server) HybridSearch(query string, topK int) ([]searchResult, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, fmt.Errorf("query must not be empty")
	}
	if len(query) > maxSearchQueryBytes {
		return nil, fmt.Errorf("query must not exceed %d bytes", maxSearchQueryBytes)
	}
	if topK < 1 || topK > 100 {
		return nil, fmt.Errorf("top K must be between 1 and 100")
	}

	runtime, unlock, err := s.lockRuntime()
	if err != nil {
		return nil, err
	}
	defer unlock()

	embedding, err := runtime.runner.EmbedSingle(query)
	if err != nil {
		return nil, fmt.Errorf("embed search query: %w", err)
	}
	candidateLimit := hybridCandidateLimit(topK)
	semantic, err := runtime.vectorDB.SemanticSearch(embedding, candidateLimit)
	if err != nil {
		return nil, fmt.Errorf("semantic search: %w", err)
	}
	lexical, err := runtime.vectorDB.LexicalSearch(query, candidateLimit)
	if err != nil {
		return nil, fmt.Errorf("lexical search: %w", err)
	}

	return reciprocalRankFusion(semantic, lexical, topK), nil
}

func (s *Server) currentFiles() (map[string]indexedFile, error) {
	if s.Path == "" {
		return nil, fmt.Errorf("project path is empty")
	}
	files := make(map[string]indexedFile)
	err := filepath.WalkDir(s.Path, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		switch strings.ToLower(filepath.Ext(path)) {
		case ".md", ".txt":
		default:
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read %q: %w", path, err)
		}
		info, err := entry.Info()
		if err != nil {
			return fmt.Errorf("stat %q: %w", path, err)
		}
		hash := sha256.Sum256(content)
		files[filepath.Clean(path)] = indexedFile{
			content:    content,
			hash:       hex.EncodeToString(hash[:]),
			modifiedAt: info.ModTime().UnixNano(),
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk project directory %q: %w", s.Path, err)
	}
	return files, nil
}

func (s *Server) FilesModified() (bool, error) {
	current, err := s.currentFiles()
	if err != nil {
		return false, err
	}
	modified := false
	err = s.withResources(func(_ *modelRunner, database *vectorDB) error {
		indexed, err := database.FileHashes()
		if err != nil {
			return err
		}
		if len(indexed) != len(current) {
			modified = true
			return nil
		}
		for path, file := range current {
			if indexed[path] != file.hash {
				modified = true
				break
			}
		}
		return nil
	})
	return modified, err
}

func (s *Server) ProjectModified(path string) (bool, error) {
	path = filepath.Clean(path)
	current, err := s.currentFiles()
	if err != nil {
		return false, err
	}
	file, exists := current[path]
	modified := false
	err = s.withResources(func(_ *modelRunner, database *vectorDB) error {
		indexedHash, indexed, err := database.FileHash(path)
		if err != nil {
			return err
		}
		modified = exists != indexed || (exists && indexedHash != file.hash)
		return nil
	})
	return modified, err
}

func (s *Server) IndexDirectory(onProgressRaw func(PhaseType, string, float32)) (returnErr error) {
	onProgress := func(status PhaseType, message string, progress float32) {
		if onProgressRaw != nil {
			onProgressRaw(status, message, progress)
		}
	}
	onProgress(PhaseStart, "Scanning project files", 0)
	defer func() {
		if returnErr != nil {
				onProgress(PhaseError, returnErr.Error(), 0)
		}
	}()

	current, err := s.currentFiles()
	if err != nil {
		return err
	}
	err = s.withResources(func(runner *modelRunner, database *vectorDB) error {
		indexed, err := database.FileHashes()
		if err != nil {
			return err
		}

		type pendingFile struct {
			path   string
			file   indexedFile
			chunks []DocumentChunk
		}
		changedPaths := make([]string, 0)
		for path, file := range current {
			if indexed[path] != file.hash {
				changedPaths = append(changedPaths, path)
			}
		}
		sort.Strings(changedPaths)
		pending := make([]pendingFile, 0, len(changedPaths))
		workTotal := 0
		for _, path := range changedPaths {
			file := current[path]
			encodedChunks, err := runner.tokenizer.EncodeDocument(string(file.content))
			if err != nil {
				return fmt.Errorf("tokenize %q: %w", path, err)
			}
			pending = append(pending, pendingFile{path: path, file: file, chunks: encodedChunks})
			workTotal += len(encodedChunks) + 1
		}

		deletedPaths := make([]string, 0)
		for path := range indexed {
			if _, exists := current[path]; !exists {
				deletedPaths = append(deletedPaths, path)
			}
		}
		sort.Strings(deletedPaths)
		workTotal += len(deletedPaths)
		workDone := 0
		updateProgress := func(message string) {
			progress := float32(1)
			if workTotal > 0 {
				progress = float32(workDone) / float32(workTotal)
			}
				onProgress(PhaseProgress, message, progress)
		}

		for _, item := range pending {
			chunks := make([]chunkInput, 0, len(item.chunks))
			for _, encoded := range item.chunks {
				vector, err := runner.embedChunk(encoded)
				if err != nil {
					return fmt.Errorf("embed chunk from %q: %w", item.path, err)
				}
				values := make([]float64, len(vector))
				for index, value := range vector {
					values[index] = float64(value)
				}
				chunks = append(chunks, chunkInput{Text: encoded.Text, Vector: values})
				workDone++
				updateProgress("Indexing " + filepath.Base(item.path))
			}
			if err := database.UpsertFile(filesInput{
				Filepath:   item.path,
				FileHash:   item.file.hash,
				ModifiedAt: item.file.modifiedAt,
				Chunks:     chunks,
			}); err != nil {
				return fmt.Errorf("index %q: %w", item.path, err)
			}
			workDone++
			updateProgress("Indexed " + filepath.Base(item.path))
		}

		for _, path := range deletedPaths {
			if err := database.DeleteFile(path); err != nil {
				return fmt.Errorf("remove deleted file %q from index: %w", path, err)
			}
			workDone++
			updateProgress("Removing " + filepath.Base(path))
		}
		return nil
	})
	if err != nil {
		return err
	}
	onProgress(PhaseComplete, "Project indexing complete", 1)
	return nil
}

func (s *Server) IsRunning() bool {
	if s.httpRuntime == nil {
		return false
	}
	s.httpRuntime.mu.Lock()
	defer s.httpRuntime.mu.Unlock()
	return s.httpRuntime.server != nil && s.Status != StatusOffline
}

func (s *Server) Delete() error {
	if err := s.Stop(); err != nil {
		return err
	}
	return (&vectorDB{dbPath: s.dbPath}).DeleteDatabase()
}

func (s *Server) ModifyModel(model string) error {
	if model == s.Model {
		return nil
	}
	probe, err := createRunner(model, s.files)
	if err != nil {
		return fmt.Errorf("load replacement model: %w", err)
	}
	probe.Close()

	if err := s.Stop(); err != nil {
		return err
	}
	if err := (&vectorDB{dbPath: s.dbPath}).DeleteDatabase(); err != nil {
		return err
	}
	s.Model = model
	return nil
}

func (s *Server) RenameMCPServer(name string) {
	s.CreateMcpServer(name, s.tools)
}
