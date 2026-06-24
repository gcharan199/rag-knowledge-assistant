package gemini

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/genai"
)

// genaiClient is the real Client backed by Google's genai SDK. It is the only
// type in the codebase that touches the SDK; everything else depends on the
// Client interface.
type genaiClient struct {
	sdk        *genai.Client
	embedModel string
	genModel   string
	// embedDim, when > 0, truncates embeddings to this dimensionality via the
	// SDK's OutputDimensionality. Smaller vectors are cheaper to store and
	// compare with negligible quality loss for retrieval.
	embedDim int
}

// Config holds the parameters needed to construct the real client.
type Config struct {
	APIKey     string
	EmbedModel string
	GenModel   string
	EmbedDim   int
}

// New constructs a real Gemini-backed Client. It returns an error if the API
// key is empty so callers can fall back to a fake in environments without one.
func New(ctx context.Context, cfg Config) (Client, error) {
	if cfg.APIKey == "" {
		return nil, errors.New("gemini: API key is required")
	}
	sdk, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  cfg.APIKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("gemini: new client: %w", err)
	}
	return &genaiClient{
		sdk:        sdk,
		embedModel: cfg.EmbedModel,
		genModel:   cfg.GenModel,
		embedDim:   cfg.EmbedDim,
	}, nil
}

// Embed embeds each text via the embedding model. The SDK's EmbedContent
// accepts a batch of Content and returns one embedding per Content, so we
// pass all texts in a single request. docMode picks the task type, which
// tunes the embedding for either the document or the query side of retrieval.
func (c *genaiClient) Embed(ctx context.Context, texts []string, docMode bool) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}

	contents := make([]*genai.Content, 0, len(texts))
	for _, t := range texts {
		// genai.Text builds a []*Content of length 1; we want one Content
		// per text in a single batch, so take its single element.
		contents = append(contents, genai.Text(t)...)
	}

	taskType := "RETRIEVAL_QUERY"
	if docMode {
		taskType = "RETRIEVAL_DOCUMENT"
	}
	cfg := &genai.EmbedContentConfig{TaskType: taskType}
	if c.embedDim > 0 {
		dim := int32(c.embedDim)
		cfg.OutputDimensionality = &dim
	}

	resp, err := c.sdk.Models.EmbedContent(ctx, c.embedModel, contents, cfg)
	if err != nil {
		return nil, fmt.Errorf("gemini: embed: %w", err)
	}
	if len(resp.Embeddings) != len(texts) {
		return nil, fmt.Errorf("gemini: embed returned %d vectors for %d inputs", len(resp.Embeddings), len(texts))
	}

	out := make([][]float32, len(resp.Embeddings))
	for i, e := range resp.Embeddings {
		if e == nil || len(e.Values) == 0 {
			return nil, fmt.Errorf("gemini: embed returned empty vector at index %d", i)
		}
		out[i] = e.Values
	}
	return out, nil
}

// Generate runs the generation model with a system instruction and prompt.
// Temperature is held low so answers stay tightly grounded in the supplied
// context rather than drifting into the model's parametric memory.
func (c *genaiClient) Generate(ctx context.Context, systemInstruction, prompt string) (string, error) {
	cfg := &genai.GenerateContentConfig{
		Temperature: genai.Ptr[float32](0.1),
	}
	if systemInstruction != "" {
		cfg.SystemInstruction = &genai.Content{
			Parts: []*genai.Part{{Text: systemInstruction}},
		}
	}
	resp, err := c.sdk.Models.GenerateContent(ctx, c.genModel, genai.Text(prompt), cfg)
	if err != nil {
		return "", fmt.Errorf("gemini: generate: %w", err)
	}
	return resp.Text(), nil
}
