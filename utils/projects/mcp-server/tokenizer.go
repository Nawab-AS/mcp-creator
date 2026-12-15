package mcpServer

import (
	"fmt"
	"strings"

	"github.com/daulet/tokenizers"
)

type Tokenizer struct {
	tk                *tokenizers.Tokenizer
	maxSequenceLength int
	clsID             uint32
	sepID             uint32
}

type DocumentChunk struct {
	Text          string
	InputIDs      []int32
	AttentionMask []int32
	TokenTypeIDs  []int32
}

func LoadTokenizer(tokenizerPath string, maxSequenceLength int) (*Tokenizer, error) {
	if maxSequenceLength <= 0 {
		return nil, fmt.Errorf("tokenizer max sequence length must be positive")
	}

	tk, err := tokenizers.FromFile(tokenizerPath)
	if err != nil {
		return nil, fmt.Errorf("error loading tokenizer from path: %w", err)
	}

	// Get special token IDs by encoding empty string with special tokens
	specialEnc := tk.EncodeWithOptions("", true,
		tokenizers.WithReturnAttentionMask(),
		tokenizers.WithReturnSpecialTokensMask(),
	)
	if len(specialEnc.IDs) < 2 {
		tk.Close()
		return nil, fmt.Errorf("tokenizer returned fewer than two special tokens")
	}
	clsID := specialEnc.IDs[0]
	sepID := specialEnc.IDs[len(specialEnc.IDs)-1]

	// validate maxSequenceLength
	maxContentTokens := maxSequenceLength - num_special_tokens // account for [CLS] + [SEP]
	if maxContentTokens <= 0 {
		tk.Close()
		return nil, fmt.Errorf("max sequence length is too small")
	} else if chunk_overlap < 0 || chunk_overlap >= maxContentTokens {
		tk.Close()
		return nil, fmt.Errorf("chunk token overlap (%d) must be between 0 and %d", chunk_overlap, maxContentTokens)
	}

	return &Tokenizer{
		tk:                tk,
		maxSequenceLength: maxSequenceLength,
		clsID:             clsID,
		sepID:             sepID,
	}, nil
}

func (t *Tokenizer) Close() {
	if t.tk != nil {
		t.tk.Close()
		t.tk = nil
	}
}

func (t *Tokenizer) EncodeSingle(text string) (DocumentChunk, error) {
	if strings.TrimSpace(text) == "" {
		return DocumentChunk{}, fmt.Errorf("no chunks generated")
	}

	opts := []tokenizers.EncodeOption{
		tokenizers.WithReturnAttentionMask(),
		tokenizers.WithReturnTypeIDs(),
	}
	encoding := t.tk.EncodeWithOptions(text, true, opts...)
	if len(encoding.IDs) == 0 && len(text) > 0 {
		return DocumentChunk{}, fmt.Errorf("encoding failed")
	}
	if len(encoding.IDs) < num_special_tokens {
		return DocumentChunk{}, fmt.Errorf("tokenizer returned fewer than two special tokens")
	}

	// Truncate to maxSequenceLength
	inputIDs := singleSequenceIDs(encoding.IDs, t.maxSequenceLength, t.sepID)
	attentionMask := make([]int32, len(inputIDs))
	for index := range attentionMask {
		attentionMask[index] = 1
	}
	tokenTypeIDs := make([]int32, len(inputIDs))
	// Copy type IDs if available, otherwise zeros
	if len(encoding.TypeIDs) >= len(inputIDs) {
		for i := range inputIDs {
			tokenTypeIDs[i] = int32(encoding.TypeIDs[i])
		}
	}

	return DocumentChunk{
		Text:          text,
		InputIDs:      inputIDs,
		AttentionMask: attentionMask,
		TokenTypeIDs:  tokenTypeIDs,
	}, nil
}

func singleSequenceIDs(ids []uint32, maxLength int, sepID uint32) []int32 {
	length := min(len(ids), maxLength)
	sequence := make([]int32, length)
	for index := range sequence {
		sequence[index] = int32(ids[index])
	}
	if len(ids) > maxLength && length > 0 {
		sequence[length-1] = int32(sepID)
	}
	return sequence
}

func (t *Tokenizer) EncodeDocument(document string) ([]DocumentChunk, error) {
	chunks := make([]DocumentChunk, 0)
	if strings.TrimSpace(document) == "" {
		return chunks, nil
	}

	maxContentTokens := t.maxSequenceLength - num_special_tokens

	// Encode full document WITHOUT special tokens to get accurate offsets
	opts := []tokenizers.EncodeOption{
		tokenizers.WithReturnOffsets(),
		tokenizers.WithReturnAttentionMask(),
		tokenizers.WithReturnTypeIDs(),
	}
	fullEnc, err := t.tk.EncodeWithOptionsErr(document, false, opts...)
	if err != nil {
		return nil, fmt.Errorf("error encoding document: %w", err)
	}
	if len(fullEnc.IDs) == 0 && len(document) > 0 {
		return nil, fmt.Errorf("encoding failed")
	}
	if len(fullEnc.Offsets) != len(fullEnc.IDs) {
		return nil, fmt.Errorf("tokenizer returned %d offsets for %d document tokens", len(fullEnc.Offsets), len(fullEnc.IDs))
	}

	// Convert to chunks
	totalTokens := int32(len(fullEnc.IDs))
	stride := int32(maxContentTokens - chunk_overlap)
	numChunks := (totalTokens + stride - 1) / stride
	chunks = make([]DocumentChunk, 0, numChunks)

	for start := int32(0); start < totalTokens; start += stride {
		end := min(start+int32(maxContentTokens), totalTokens)

		// Tokenizer offsets are byte positions in the original document.
		chunkText, err := textFromByteOffsets(
			document,
			fullEnc.Offsets[start][0],
			fullEnc.Offsets[end-1][1],
		)
		if err != nil {
			return nil, fmt.Errorf("invalid tokenizer offsets for document chunk: %w", err)
		}

		contentTypeIDs := fullEnc.TypeIDs
		if len(contentTypeIDs) >= int(end) {
			contentTypeIDs = contentTypeIDs[start:end]
		} else {
			contentTypeIDs = nil
		}
		inputIDs, tokenTypeIDs := sequenceWithSpecialTokens(
			fullEnc.IDs[start:end],
			contentTypeIDs,
			t.clsID,
			t.sepID,
		)
		seqLen := len(inputIDs)

		attentionMask := make([]int32, seqLen)
		for i := range inputIDs {
			attentionMask[i] = 1
		}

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

func sequenceWithSpecialTokens(contentIDs, contentTypeIDs []uint32, clsID, sepID uint32) ([]int32, []int32) {
	inputIDs := make([]int32, len(contentIDs)+num_special_tokens)
	tokenTypeIDs := make([]int32, len(inputIDs))
	inputIDs[0] = int32(clsID)
	inputIDs[len(inputIDs)-1] = int32(sepID)

	for index, id := range contentIDs {
		inputIDs[index+1] = int32(id)
		if index < len(contentTypeIDs) {
			tokenTypeIDs[index+1] = int32(contentTypeIDs[index])
		}
	}
	return inputIDs, tokenTypeIDs
}

func textFromByteOffsets(text string, start, end uint) (string, error) {
	if start > end || end > uint(len(text)) {
		return "", fmt.Errorf("range [%d:%d] exceeds document byte length %d", start, end, len(text))
	}
	return text[start:end], nil
}
