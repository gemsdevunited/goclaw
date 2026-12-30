package http

import (
	"github.com/nextlevelbuilder/goclaw/internal/providers"
	"github.com/nextlevelbuilder/goclaw/internal/store"
)

// bailianModels returns a hardcoded list of models available on the
// Bailian Coding platform (coding-intl.dashscope.aliyuncs.com).
// The platform does not expose a /v1/models endpoint.
func bailianModels() []ModelInfo {
	return []ModelInfo{
		// qwen3.7-plus: Text Generation + Deep Thinking + Visual Understanding.
		{ID: "qwen3.7-plus", Name: "Qwen 3.7 Plus"},
		{ID: "qwen3.6-plus", Name: "Qwen 3.6 Plus"},
		{ID: "qwen3.5-plus", Name: "Qwen 3.5 Plus"},
		{ID: "kimi-k2.5", Name: "Kimi K2.5"},
		{ID: "GLM-5", Name: "GLM-5"},
		{ID: "MiniMax-M2.5", Name: "MiniMax M2.5"},
		{ID: "qwen3-max-2026-01-23", Name: "Qwen 3 Max (2026-01-23)"},
		{ID: "qwen3-coder-next", Name: "Qwen 3 Coder Next"},
		{ID: "qwen3-coder-plus", Name: "Qwen 3 Coder Plus"},
		{ID: "glm-4.7", Name: "GLM 4.7"},
	}
}

// minimaxModels returns a hardcoded list of MiniMax models.
// MiniMax does not expose a /v1/models endpoint.
//
// The M2.x family was retired by MiniMax on 2026-11-18 and is no longer listed;
// agents already pinned to those IDs still pass the model through unchanged.
// MiniMax-H3-Image (/v1/images/generations) and MiniMax-H3 video
// (/v2/video_generation) use new endpoints the create_image / create_video
// tools do not speak yet, so they are intentionally not listed here.
func minimaxModels() []ModelInfo {
	return withReasoningCapabilities([]ModelInfo{
		// Chat / text
		{ID: store.MiniMaxDefaultModel, Name: "MiniMax M3"},
		{ID: "MiniMax-M3.1-Flash", Name: "MiniMax M3.1 Flash"},
		{ID: "MiniMax-Text-01", Name: "MiniMax Text 01"},
		{ID: "MiniMax-M1", Name: "MiniMax M1"},
		// Image generation
		{ID: "image-01", Name: "Image 01"},
		// Video generation
		{ID: "MiniMax-Hailuo-2.3", Name: "Hailuo Video 2.3"},
		{ID: "MiniMax-Hailuo-02", Name: "Hailuo Video 02"},
		{ID: "T2V-01-Director", Name: "T2V-01 Director"},
		// Music generation
		{ID: "music-2.5+", Name: "Music 2.5+"},
		{ID: "music-2.5", Name: "Music 2.5"},
		// TTS
		{ID: "speech-2.8-hd", Name: "Speech 2.8 HD"},
		{ID: "speech-2.8-turbo", Name: "Speech 2.8 Turbo"},
		{ID: "speech-2.6-hd", Name: "Speech 2.6 HD"},
		{ID: "speech-2.6-turbo", Name: "Speech 2.6 Turbo"},
		{ID: "speech-02-hd", Name: "Speech 02 HD"},
		{ID: "speech-02-turbo", Name: "Speech 02 Turbo"},
	})
}

// zaiModels returns a hardcoded list of Z.AI GLM models.
// Z.AI supports OpenAI-compatible chat completions, but /models availability is
// not required for GoClaw's model picker.
func zaiModels() []ModelInfo {
	return []ModelInfo{
		{ID: store.ZaiDefaultModel, Name: "GLM 5.2"},
		{ID: "glm-5.1", Name: "GLM 5.1"},
		{ID: "glm-5-turbo", Name: "GLM 5 Turbo"},
		{ID: "glm-5", Name: "GLM 5"},
		{ID: "glm-4.7", Name: "GLM 4.7"},
		{ID: "glm-4.7-flash", Name: "GLM 4.7 Flash"},
		{ID: "glm-4.7-flashx", Name: "GLM 4.7 FlashX"},
		{ID: "glm-4.6", Name: "GLM 4.6"},
		{ID: "glm-4.5", Name: "GLM 4.5"},
		{ID: "glm-4.5-air", Name: "GLM 4.5 Air"},
		{ID: "glm-4.5-x", Name: "GLM 4.5 X"},
		{ID: "glm-4.5-airx", Name: "GLM 4.5 AirX"},
		{ID: "glm-4.5-flash", Name: "GLM 4.5 Flash"},
		{ID: "glm-4-32b-0414-128k", Name: "GLM 4 32B 0414 128K"},
	}
}

// dashScopeModels returns a hardcoded list of DashScope (Qwen) models.
// DashScope does not expose a standard /v1/models endpoint.
func dashScopeModels() []ModelInfo {
	return []ModelInfo{
		// Qwen3.6 series — Agentic Coding + 1M context
		{ID: "qwen3.6-plus", Name: "Qwen 3.6 Plus"},
		// Qwen3.5 series — Text Generation + Deep Thinking + Visual Understanding
		{ID: "qwen3.5-plus", Name: "Qwen 3.5 Plus"},
		{ID: "qwen3.5-flash", Name: "Qwen 3.5 Flash"},
		{ID: "qwen3.5-turbo", Name: "Qwen 3.5 Turbo"},
		// Qwen3 hosted series — Text + Thinking
		{ID: "qwen3-max", Name: "Qwen 3 Max"},
		{ID: "qwen3-plus", Name: "Qwen 3 Plus"},
		{ID: "qwen3-turbo", Name: "Qwen 3 Turbo"},
		// Image generation
		{ID: "wan2.6-image", Name: "Wan 2.6 Image"},
		{ID: "wan2.1-image", Name: "Wan 2.1 Image"},
		// Video generation
		{ID: "wan2.6-video", Name: "Wan 2.6 Video"},
	}
}

// claudeCLIModels returns the model aliases accepted by the Claude CLI.
func claudeCLIModels() []ModelInfo {
	return []ModelInfo{
		{ID: "sonnet", Name: "Sonnet"},
		{ID: "opus", Name: "Opus"},
		{ID: "haiku", Name: "Haiku"},
	}
}

// acpModels returns the model aliases for ACP-compatible coding agents.
func acpModels() []ModelInfo {
	return []ModelInfo{
		{ID: "claude", Name: "Claude"},
		{ID: "codex", Name: "Codex"},
		{ID: "gemini", Name: "Gemini"},
	}
}

// chatGPTOAuthModels returns models available via ChatGPT OAuth integration.
// Mirrors the user-visible ("visibility": "list") entries of the upstream Codex
// catalog (openai/codex codex-rs/models-manager/models.json), ordered by the
// upstream priority. Retired models (gpt-5.4 and older) were dropped upstream;
// agents already pinned to them keep working via pass-through model IDs.
func chatGPTOAuthModels() []ModelInfo {
	return withReasoningCapabilities([]ModelInfo{
		{ID: "gpt-6.2-sol", Name: "GPT-6.2 Sol"},
		{ID: "gpt-6.2-astra", Name: "GPT-6.2 Astra"},
		{ID: "gpt-6.1-terra", Name: "GPT-6.1 Terra"},
		{ID: "gpt-6.1-sol", Name: "GPT-6.1 Sol"},
		{ID: "gpt-6-astra", Name: "GPT-6 Astra"},
		{ID: "gpt-6-sol", Name: "GPT-6 Sol"},
		{ID: "gpt-6-luna", Name: "GPT-6 Luna"},
		{ID: "gpt-5.6-sol", Name: "GPT-5.6 Sol"},
		{ID: "gpt-5.6-terra", Name: "GPT-5.6 Terra"},
		{ID: "gpt-5.6-luna", Name: "GPT-5.6 Luna"},
		{ID: providers.DefaultCodexModel, Name: "GPT-5.5"},
	})
}

// clefModels returns the models supported by Cloudflare Workers AI Clef.
func clefModels() []ModelInfo {
	return []ModelInfo{
		{ID: "@cf/cloudflare/clef-flash", Name: "Clef Flash (9B Sub-40ms)", Category: "decision"},
		{ID: "@cf/cloudflare/clef", Name: "Clef (27B Multimodal)", Category: "decision"},
	}
}

// jevModels returns the models supported by TypeSafe AI Jev.
func jevModels() []ModelInfo {
	return []ModelInfo{
		{ID: "jev-latest", Name: "Jev Latest (TypeSafe AI Flagship)", Category: "decision"},
		{ID: "jev-preview", Name: "Jev Preview", Category: "decision"},
		{ID: "jev-1.14.0", Name: "Jev 1.14.0", Category: "decision"},
		{ID: "jev-1.13.0", Name: "Jev 1.13.0", Category: "decision"},
	}
}

// openAIDecisionModels returns the models supported by OpenAI Decisions API.
func openAIDecisionModels() []ModelInfo {
	return []ModelInfo{
		{ID: "gpt-6-luna", Name: "GPT-6 Luna (OpenAI Decisions API)", Category: "decision"},
	}
}
