package providers

import (
	"context"
	"testing"
)

type testThinkingProvider struct {
	thinking bool
}

func (p testThinkingProvider) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	return nil, nil
}
func (p testThinkingProvider) ChatStream(ctx context.Context, req ChatRequest, onChunk func(StreamChunk)) (*ChatResponse, error) {
	return nil, nil
}
func (p testThinkingProvider) DefaultModel() string   { return "gpt-5.4" }
func (p testThinkingProvider) Name() string           { return "test" }
func (p testThinkingProvider) SupportsThinking() bool { return p.thinking }

func TestLookupReasoningCapability(t *testing.T) {
	capability := LookupReasoningCapability("openai/gpt-5.1-codex-max")
	if capability == nil {
		t.Fatal("LookupReasoningCapability() = nil, want capability")
	}
	if !capability.Supports("xhigh") {
		t.Fatal("expected gpt-5.1-codex-max to support xhigh")
	}
	if capability.Supports("low") {
		t.Fatal("expected gpt-5.1-codex-max to reject low")
	}

	capability = LookupReasoningCapability("gpt-5.5")
	if capability == nil {
		t.Fatal("LookupReasoningCapability(gpt-5.5) = nil, want capability")
	}
	if capability.DefaultEffort != "medium" {
		t.Fatalf("gpt-5.5 default_effort = %q, want medium", capability.DefaultEffort)
	}
}

func TestResolveReasoningDecisionDowngradesUnsupportedEffort(t *testing.T) {
	decision := ResolveReasoningDecision(testThinkingProvider{thinking: true}, "gpt-5.1-codex", "xhigh", "downgrade", "reasoning")
	if decision.EffectiveEffort != "high" {
		t.Fatalf("EffectiveEffort = %q, want high", decision.EffectiveEffort)
	}
	if decision.RequestEffort() != "high" {
		t.Fatalf("RequestEffort() = %q, want high", decision.RequestEffort())
	}
}

func TestResolveReasoningDecisionDowngradeNeverRaisesEffort(t *testing.T) {
	decision := ResolveReasoningDecision(testThinkingProvider{thinking: true}, "gpt-5.1-codex-max", "low", "downgrade", "reasoning")
	if decision.EffectiveEffort != "none" {
		t.Fatalf("EffectiveEffort = %q, want none", decision.EffectiveEffort)
	}
	if decision.RequestEffort() != "none" {
		t.Fatalf("RequestEffort() = %q, want none", decision.RequestEffort())
	}
}

func TestResolveReasoningDecisionDowngradeDisablesWhenNoLowerLevelExists(t *testing.T) {
	decision := ResolveReasoningDecision(testThinkingProvider{thinking: true}, "gpt-5.1-codex", "minimal", "downgrade", "reasoning")
	if decision.EffectiveEffort != "off" {
		t.Fatalf("EffectiveEffort = %q, want off", decision.EffectiveEffort)
	}
	if decision.RequestEffort() != "" {
		t.Fatalf("RequestEffort() = %q, want empty", decision.RequestEffort())
	}
}

func TestLookupReasoningCapabilityRejectsUnknownSuffixVariants(t *testing.T) {
	if capability := LookupReasoningCapability("gpt-5.4-experimental"); capability != nil {
		t.Fatalf("LookupReasoningCapability() = %#v, want nil", capability)
	}
}

func TestResolveReasoningDecisionUsesProviderDefaultForAuto(t *testing.T) {
	decision := ResolveReasoningDecision(testThinkingProvider{thinking: true}, "gpt-5.4", "auto", "provider_default", "reasoning")
	if !decision.UsedProviderDefault {
		t.Fatal("UsedProviderDefault = false, want true")
	}
	if decision.EffectiveEffort != "none" {
		t.Fatalf("EffectiveEffort = %q, want none", decision.EffectiveEffort)
	}
	if decision.RequestEffort() != "" {
		t.Fatalf("RequestEffort() = %q, want empty", decision.RequestEffort())
	}
}

func TestResolveReasoningDecisionDisablesWhenProviderCannotReason(t *testing.T) {
	decision := ResolveReasoningDecision(testThinkingProvider{}, "gpt-5.4", "high", "downgrade", "thinking_level")
	if decision.EffectiveEffort != "off" {
		t.Fatalf("EffectiveEffort = %q, want off", decision.EffectiveEffort)
	}
}

func TestGPT6ReasoningCapabilitySupportsMaxAndUltra(t *testing.T) {
	capability := LookupReasoningCapability("gpt-6.2-sol")
	if capability == nil {
		t.Fatal("LookupReasoningCapability(gpt-6.2-sol) = nil, want capability")
	}
	if !capability.Supports("max") || !capability.Supports("ultra") {
		t.Fatalf("gpt-6.2-sol levels = %#v, want max and ultra", capability.Levels)
	}
	if capability.Supports("none") {
		t.Fatal("expected gpt-6.2-sol to reject none")
	}
	if capability.DefaultEffort != "low" {
		t.Fatalf("gpt-6.2-sol default_effort = %q, want low", capability.DefaultEffort)
	}
}

func TestNormalizeReasoningEffortAcceptsMaxAndUltra(t *testing.T) {
	for _, level := range []string{"max", "ultra", " ULTRA "} {
		if got := NormalizeReasoningEffort(level); got == "" {
			t.Fatalf("NormalizeReasoningEffort(%q) = empty, want accepted", level)
		}
	}
}

func TestResolveReasoningDecisionDowngradesUltraToMaxOnLuna(t *testing.T) {
	decision := ResolveReasoningDecision(testThinkingProvider{thinking: true}, "gpt-6-luna", "ultra", "downgrade", "reasoning")
	if decision.EffectiveEffort != "max" {
		t.Fatalf("EffectiveEffort = %q, want max", decision.EffectiveEffort)
	}
}

func TestResolveReasoningDecisionDowngradesMaxToXHighOnOlderModel(t *testing.T) {
	decision := ResolveReasoningDecision(testThinkingProvider{thinking: true}, "gpt-5.5", "max", "downgrade", "reasoning")
	if decision.EffectiveEffort != "xhigh" {
		t.Fatalf("EffectiveEffort = %q, want xhigh", decision.EffectiveEffort)
	}
}

func TestMiniMaxM31FlashNeverSendsNone(t *testing.T) {
	// MiniMax rejects reasoning_effort=none with HTTP 400; a "none" request must
	// resolve to omitting the param (model default "max") instead of passing it.
	decision := ResolveReasoningDecision(testThinkingProvider{thinking: true}, "MiniMax-M3.1-Flash", "none", "downgrade", "reasoning")
	if decision.RequestEffort() != "" {
		t.Fatalf("RequestEffort() = %q, want empty", decision.RequestEffort())
	}
	decision = ResolveReasoningDecision(testThinkingProvider{thinking: true}, "MiniMax-M3.1-Flash", "ultra", "downgrade", "reasoning")
	if decision.EffectiveEffort != "max" {
		t.Fatalf("EffectiveEffort = %q, want max", decision.EffectiveEffort)
	}
}
