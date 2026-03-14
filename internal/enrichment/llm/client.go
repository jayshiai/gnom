package llm

import "github.com/jayshiai/gnom/internal/interfaces"

func NewClient(provider, apiKey, model, baseURL string) interfaces.LLMClient {
	switch provider {
	case "openai":
		opts := []OpenAIClientOption{}
		if model != "" {
			opts = append(opts, WithOpenAIModel(model))
		}
		if baseURL != "" {
			opts = append(opts, WithOpenAIBaseURL(baseURL))
		}
		return NewOpenAIClient(apiKey, opts...)
	default:
		opts := []AnthropicClientOption{}
		if model != "" {
			opts = append(opts, WithAnthropicModel(model))
		}
		if baseURL != "" {
			opts = append(opts, WithAnthropicBaseURL(baseURL))
		}
		return NewAnthropicClient(apiKey, opts...)
	}
}
