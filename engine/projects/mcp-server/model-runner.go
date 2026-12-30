package mcpServer

import (
	"fmt"
	"mcp-creator/engine/files"
	"path/filepath"
	"strings"
	"sync"

	ort "github.com/yalue/onnxruntime_go"
)

type modelRunner struct {
	mu          sync.Mutex
	tokenizer   *Tokenizer
	inputs      []ort.InputOutputInfo
	outputNames []string
	outputSize  int
	session     *ort.DynamicAdvancedSession
}

type BatchTensors struct {
	BatchSize     int64
	SeqLen        int64
	InputIDs      []int64
	AttentionMask []int64
	TokenTypeIDs  []int64
}

func createRunner(name string, fileManager *files.Files) (*modelRunner, error) {
	if !ort.IsInitialized() {
		return nil, fmt.Errorf("ONNX Runtime is not ready")
	}
	if fileManager == nil {
		return nil, fmt.Errorf("file manager is not initialized")
	}
	modelDir := fileManager.ModelStorageDirectory(name)
	modelPath := filepath.Join(modelDir, "model.onnx")
	tokenizerPath := filepath.Join(modelDir, "tokenizer.json")

	// get model IO info
	inputs, outputs, err := ort.GetInputOutputInfo(modelPath)
	if err != nil {
		return nil, fmt.Errorf("failed to inspect model I/O: %w", err)
	} else if len(inputs) == 0 {
		return nil, fmt.Errorf("model has no inputs")
	} else if len(outputs) == 0 {
		return nil, fmt.Errorf("model has no outputs")
	}

	inputNames := make([]string, len(inputs))
	for i, in := range inputs {
		inputNames[i] = in.Name
	}

	// Prefer sentence_embedding if multiple outputs exist; otherwise take the first (usually last_hidden_state)
	selectedOutput := outputs[0]
	for _, out := range outputs {
		if out.Name == "sentence_embedding" {
			selectedOutput = out
			break
		}
	}
	outputSize, err := fixedOutputDimension(selectedOutput)
	if err != nil {
		return nil, err
	}

	// load tokenizer
	tokenizer, err := LoadTokenizer(tokenizerPath, 512)
	if err != nil {
		return nil, fmt.Errorf("failed to load tokenizer: %w", err)
	}

	// load model into a persistent session
	session, err := ort.NewDynamicAdvancedSession(modelPath, inputNames, []string{selectedOutput.Name}, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create ONNX session: %w", err)
	}

	return &modelRunner{
		tokenizer:   tokenizer,
		inputs:      inputs,
		outputNames: []string{selectedOutput.Name},
		outputSize:  outputSize,
		session:     session,
	}, nil
}

func fixedOutputDimension(output ort.InputOutputInfo) (int, error) {
	for index := len(output.Dimensions) - 1; index >= 0; index-- {
		if output.Dimensions[index] > 1 {
			return int(output.Dimensions[index]), nil
		}
	}
	return 0, fmt.Errorf("model output %q has no fixed embedding dimension: %v", output.Name, output.Dimensions)
}

func (r *modelRunner) EmbedSingle(text string) ([]float32, error) {
	chunk, err := r.tokenizer.EncodeSingle(text)
	if err != nil {
		return nil, err
	}
	return r.embedChunk(chunk)
}

func (r *modelRunner) EmbedDocument(document string) ([][]float32, error) {
	chunks, err := r.tokenizer.EncodeDocument(document)
	if err != nil {
		return nil, err
	}

	embeddings := make([][]float32, 0, len(chunks))
	for _, chunk := range chunks {
		embedding, err := r.embedChunk(chunk)
		if err != nil {
			return nil, fmt.Errorf("failed to embed document chunk: %w", err)
		}
		embeddings = append(embeddings, embedding)
	}
	return embeddings, nil
}

func (r *modelRunner) Close() {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.tokenizer != nil {
		r.tokenizer.Close()
		r.tokenizer = nil
	}
	if r.session != nil {
		r.session.Destroy()
		r.session = nil
	}
}

func (r *modelRunner) embedChunk(chunk DocumentChunk) ([]float32, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.session == nil {
		return nil, fmt.Errorf("model runner is closed")
	}
	inputs := make([]ort.ArbitraryTensor, len(r.inputs))
	defer destroyTensors(inputs)
	for index, inputInfo := range r.inputs {
		input, err := buildInputTensor(inputInfo, chunk.InputIDs)
		if err != nil {
			return nil, err
		}
		inputs[index] = input
	}

	outputs := make([]ort.ArbitraryTensor, len(r.outputNames))
	defer destroyTensors(outputs)
	if err := r.session.Run(inputs, outputs); err != nil {
		return nil, err
	}

	data, shape, err := extractTensorData(outputs)
	if err != nil {
		return nil, err
	}
	if len(shape) == 3 && shape[0] == 1 {
		attentionMask := make([]int32, int(shape[1]))
		copy(attentionMask, chunk.AttentionMask)
		embeddings, err := collapseBatchEmbedding(data, shape, 1, attentionMask)
		if err != nil {
			return nil, err
		}
		return embeddings[0], nil
	}
	return collapseEmbedding(data, shape)
}

func destroyTensors(tensors []ort.ArbitraryTensor) {
	for _, tensor := range tensors {
		if tensor != nil {
			tensor.Destroy()
		}
	}
}

func collapseBatchEmbedding(data []float32, shape ort.Shape, batchSize int, attentionMask []int32) ([][]float32, error) {
	if batchSize <= 0 || len(shape) == 0 || int(shape[0]) != batchSize {
		return nil, fmt.Errorf("invalid batch embedding shape: %v", shape)
	}

	if len(shape) == 2 {
		hiddenSize := int(shape[1])
		if hiddenSize <= 0 || len(data) != batchSize*hiddenSize {
			return nil, fmt.Errorf("invalid batch embedding shape: %v", shape)
		}

		embeddings := make([][]float32, batchSize)
		for batchIndex := range embeddings {
			start := batchIndex * hiddenSize
			embeddings[batchIndex] = append([]float32(nil), data[start:start+hiddenSize]...)
		}
		return embeddings, nil
	}

	if len(shape) == 3 {
		sequenceLength := int(shape[1])
		hiddenSize := int(shape[2])
		if sequenceLength <= 0 || hiddenSize <= 0 || len(data) != batchSize*sequenceLength*hiddenSize {
			return nil, fmt.Errorf("invalid batch embedding shape: %v", shape)
		}
		if len(attentionMask) != 0 && len(attentionMask) != batchSize*sequenceLength {
			return nil, fmt.Errorf("invalid attention mask length: got %d, want %d", len(attentionMask), batchSize*sequenceLength)
		}

		embeddings := make([][]float32, batchSize)
		for batchIndex := range embeddings {
			embeddings[batchIndex] = make([]float32, hiddenSize)
			validTokenCount := 0
			for tokenIndex := 0; tokenIndex < sequenceLength; tokenIndex++ {
				if len(attentionMask) != 0 && attentionMask[batchIndex*sequenceLength+tokenIndex] == 0 {
					continue
				}
				baseIndex := (batchIndex*sequenceLength + tokenIndex) * hiddenSize
				for hiddenIndex := 0; hiddenIndex < hiddenSize; hiddenIndex++ {
					embeddings[batchIndex][hiddenIndex] += data[baseIndex+hiddenIndex]
				}
				validTokenCount++
			}
			if validTokenCount == 0 {
				return nil, fmt.Errorf("batch item %d has no valid tokens", batchIndex)
			}
			for hiddenIndex := range embeddings[batchIndex] {
				embeddings[batchIndex][hiddenIndex] /= float32(validTokenCount)
			}
		}
		return embeddings, nil
	}

	return nil, fmt.Errorf("unsupported batch embedding shape: %v", shape)
}

func buildInputTensor(info ort.InputOutputInfo, tokenIds []int32) (ort.ArbitraryTensor, error) {
	name := strings.ToLower(info.Name)
	shape := tensorShape(info, tokenIds)
	tensorSize := int(shape.FlattenedSize())
	if tensorSize <= 0 {
		return nil, fmt.Errorf("invalid input tensor shape for %s: %v", info.Name, shape)
	}

	data := inputTensorData(name, tensorSize, tokenIds)
	switch info.DataType {
	case ort.TensorElementDataTypeInt64:
		return ort.NewTensor(shape, convertToInt64(data))
	case ort.TensorElementDataTypeInt32:
		return ort.NewTensor(shape, data)
	case ort.TensorElementDataTypeFloat:
		return ort.NewTensor(shape, convertToFloat32(data))
	default:
		return nil, fmt.Errorf("unsupported input tensor type %s for %s", info.DataType.String(), info.Name)
	}
}

func inputTensorData(name string, tensorSize int, tokenIds []int32) []int32 {
	data := make([]int32, tensorSize)
	tokenCount := tensorSize
	if tokenCount > len(tokenIds) {
		tokenCount = len(tokenIds)
	}

	switch {
	case strings.Contains(name, "mask"):
		for i := 0; i < tokenCount; i++ {
			data[i] = 1
		}
	case strings.Contains(name, "position"):
		for i := 0; i < tokenCount; i++ {
			data[i] = int32(i)
		}
	case !strings.Contains(name, "type"):
		copy(data, tokenIds[:tokenCount])
	}
	return data
}

func tensorShape(info ort.InputOutputInfo, tokenIds []int32) ort.Shape {
	shape := make(ort.Shape, len(info.Dimensions))
	for i, dimension := range info.Dimensions {
		switch {
		case dimension > 0:
			shape[i] = dimension
		case i == 0:
			shape[i] = 1
		default:
			shape[i] = int64(len(tokenIds))
		}
	}

	if len(shape) == 0 {
		return ort.NewShape(int64(len(tokenIds)))
	}

	if len(shape) == 1 {
		shape[0] = int64(len(tokenIds))
		return shape
	}

	if len(shape) >= 2 {
		shape[0] = 1
		shape[1] = int64(len(tokenIds))
	}

	return shape
}

func extractTensorData(outputs []ort.ArbitraryTensor) ([]float32, ort.Shape, error) {
	for _, output := range outputs {
		if output == nil {
			continue
		}

		switch tensor := output.(type) {
		case *ort.Tensor[float32]:
			return tensor.GetData(), tensor.GetShape(), nil
		case *ort.Tensor[float64]:
			return convertToFloat32(tensor.GetData()), tensor.GetShape(), nil
		case *ort.Tensor[int64]:
			return convertToFloat32(tensor.GetData()), tensor.GetShape(), nil
		case *ort.Tensor[int32]:
			return convertToFloat32(tensor.GetData()), tensor.GetShape(), nil
		}
	}

	return nil, nil, fmt.Errorf("model did not return a tensor output")
}

func convertToFloat32[T float64 | int32 | int64](data []T) []float32 {
	converted := make([]float32, len(data))
	for i, value := range data {
		converted[i] = float32(value)
	}
	return converted
}

func convertToInt64(data []int32) []int64 {
	converted := make([]int64, len(data))
	for i, value := range data {
		converted[i] = int64(value)
	}
	return converted
}

func collapseEmbedding(data []float32, shape ort.Shape) ([]float32, error) {
	if len(shape) == 1 {
		if shape[0] <= 0 || int(shape[0]) != len(data) {
			return nil, fmt.Errorf("invalid embedding shape: %v", shape)
		}
		return append([]float32(nil), data...), nil
	}
	if (len(shape) != 2 && len(shape) != 3) || shape[0] != 1 {
		return nil, fmt.Errorf("unsupported embedding shape: %v", shape)
	}

	embeddings, err := collapseBatchEmbedding(data, shape, 1, nil)
	if err != nil {
		return nil, err
	}
	return embeddings[0], nil
}
