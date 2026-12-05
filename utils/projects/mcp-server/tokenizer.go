package mcpServer

import (
	"fmt"
	"strings"

	"github.com/sugarme/tokenizer"
	"github.com/sugarme/tokenizer/pretrained"
)

type Tokenizer struct {
	Tokenizer         *tokenizer.Tokenizer
	MaxSequenceLength int32
	clsID             int32
	sepID             int32
}

type DocumentChunk struct {
	Text          string
	InputIDs      []int32
	AttentionMask []int32
	TokenTypeIDs  []int32
}

func LoadTokenizer(tokenizer_path string, maxSequenceLength int) (*Tokenizer, error) {
	if maxSequenceLength <= 0 {
		return nil, fmt.Errorf("tokenizer max sequence length must be positive")
	}

	t, err := pretrained.FromFile(tokenizer_path)
	if err != nil {
		return nil, fmt.Errorf("error loading tokenizer from path: %w", err)
	}

	t.WithTruncation(&tokenizer.TruncationParams{
		MaxLength: maxSequenceLength,
		Stride:    chunk_overlap,
	})

	// validate maxSequenceLength
	maxContentTokens := maxSequenceLength - num_special_tokens // account for [CLS] + [SEP]
	if maxContentTokens <= 0 {
		return nil, fmt.Errorf("max sequence length is too small")
	} else if chunk_overlap < 0 || chunk_overlap >= maxContentTokens {
		return nil, fmt.Errorf("chunk token overlap (%d) must be between 0 and %d", chunk_overlap, maxContentTokens)
	}

	// Get special token IDs
	specialEnc, err := t.EncodeSingle("", true)
	if err != nil {
		return nil, fmt.Errorf("error encoding special tokens: %w", err)
	}
	if len(specialEnc.Ids) < 2 {
		return nil, fmt.Errorf("tokenizer returned fewer than two special tokens")
	}
	clsID := specialEnc.Ids[0]
	sepID := specialEnc.Ids[len(specialEnc.Ids)-1]

	return &Tokenizer{
		Tokenizer:         t,
		MaxSequenceLength: int32(maxSequenceLength),
		clsID:             int32(clsID),
		sepID:             int32(sepID),
	}, nil
}

func (t *Tokenizer) EncodeSingle(text string) (DocumentChunk, error) {
	if strings.TrimSpace(text) == "" {
		return DocumentChunk{}, fmt.Errorf("no chunks generated")
	}
	encoding, err := t.Tokenizer.EncodeSingle(text, true)
	if err != nil {
		return DocumentChunk{}, err
	}
	if len(encoding.Ids) < num_special_tokens {
		return DocumentChunk{}, fmt.Errorf("tokenizer returned fewer than two special tokens")
	}
	inputIDs := singleSequenceIDs(encoding.Ids, int(t.MaxSequenceLength), t.sepID)
	attentionMask := make([]int32, len(inputIDs))
	for index := range attentionMask {
		attentionMask[index] = 1
	}
	return DocumentChunk{
		Text:          text,
		InputIDs:      inputIDs,
		AttentionMask: attentionMask,
		TokenTypeIDs:  make([]int32, len(inputIDs)),
	}, nil
}

func singleSequenceIDs(ids []int, maxLength int, sepID int32) []int32 {
	length := min(len(ids), maxLength)
	sequence := make([]int32, length)
	for index := range sequence {
		sequence[index] = int32(ids[index])
	}
	if len(ids) > maxLength && length > 0 {
		sequence[length-1] = sepID
	}
	return sequence
}

func (t *Tokenizer) EncodeDocument(document string) ([]DocumentChunk, error) {
	chunks := make([]DocumentChunk, 0)
	if strings.TrimSpace(document) == "" {
		return chunks, nil
	}

	maxContentTokens := t.MaxSequenceLength - num_special_tokens

	// encode
	fullEnc, err := t.Tokenizer.EncodeCharOffsets(tokenizer.NewSingleEncodeInput(tokenizer.NewInputSequence(document)), false)
	if err != nil {
		return nil, fmt.Errorf("error encoding document: %w", err)
	}

	// convert into chunks
	totalTokens := int32(len(fullEnc.Ids))
	runes := []rune(document)
	stride := maxContentTokens - chunk_overlap
	numChunks := (totalTokens + stride - 1) / stride
	chunks = make([]DocumentChunk, 0, numChunks)

	for start := int32(0); start < totalTokens; start += stride {
		end := min(start+maxContentTokens, totalTokens)

		// get back the text
		charStart := max(0, fullEnc.Offsets[start][0])
		charEnd := min(len(runes), fullEnc.Offsets[end-1][1])
		chunkText := string(runes[charStart:charEnd])

		// Convert token IDs to the format used by ONNX inputs.
		span := fullEnc.Ids[start:end]
		seqLen := len(span) + num_special_tokens

		// initialized as all 0s
		inputIDs := make([]int32, seqLen)
		attentionMask := make([]int32, seqLen)
		tokenTypeIDs := make([]int32, seqLen)

		inputIDs[0] = t.clsID
		attentionMask[0] = 1
		for i, id := range span {
			inputIDs[i+1] = int32(id)
			attentionMask[i+1] = 1
		}
		inputIDs[seqLen-1] = t.sepID
		attentionMask[seqLen-1] = 1

		chunks = append(chunks, DocumentChunk{
			Text:          chunkText,
			InputIDs:      inputIDs,
			AttentionMask: attentionMask,
			TokenTypeIDs:  tokenTypeIDs,
		})

		if end == totalTokens {
			break
		}
	}
	return chunks, nil
}
