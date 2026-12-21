package service

import (
	"context"
	"log/slog"
)

// FinalizeGeminiUsageFallback runs after the exact-ledger recovery attempt. It
// preserves complete reported zeros and never labels an estimate as a provider
// measurement. An incomplete interrupted stream may treat a zero prompt count as
// unreported when the original request proves it contained semantic input.
// Financial effects remain exclusively in RecordUsage and its original dedup.
func (s *GatewayService) FinalizeGeminiUsageFallback(ctx context.Context, input *RecordUsageInput) {
	// Synthetic acceptance samples must not train production calibration or
	// initiate ledger/count recovery, even if a caller reaches settlement.
	if isChannelAcceptanceAudit(ctx) {
		return
	}
	if input != nil && input.Result != nil && len(input.Result.ContinuationResults) > 0 {
		if validateForwardContinuationResults(input.Result) != nil {
			return
		}
		for _, round := range input.Result.ContinuationResults {
			child := *input
			child.Result = round
			s.FinalizeGeminiUsageFallback(ctx, &child)
		}
		refreshForwardContinuationUsage(input.Result)
		return
	}
	if input == nil || input.Result == nil || !input.Result.RequireMeasuredUsage {
		return
	}
	result := input.Result
	evidence := result.GeminiUsageFallback
	if evidence != nil && evidence.Input != nil {
		defer func() { evidence.Input.CountRequest = nil }()
	}
	if result.GeminiUsageFinalized {
		return
	}
	if result.MeasuredUsageComplete {
		if evidence != nil && evidence.Input != nil && result.InputTokensSource == UsageTokenSourceUpstream {
			geminiObserveInputCalibration(evidence.Input.CalibrationKey, evidence.Input.Tokens,
				result.Usage.InputTokens+result.Usage.CacheReadInputTokens)
		}
		result.GeminiUsageFinalized = true
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	inputMethod, outputMethod := "provider_usage", "provider_usage"
	accepted := evidence != nil && evidence.UpstreamAccepted
	interruptedZeroInput := result.Stream && result.ClientDisconnect && !result.MeasuredUsageComplete &&
		result.InputTokensSource == UsageTokenSourceUpstream && result.Usage.InputTokens == 0 &&
		result.Usage.CacheReadInputTokens == 0 && evidence != nil && evidence.Input != nil &&
		evidence.Input.Known && evidence.Input.HasSemanticInput && evidence.Input.Tokens > 0
	if interruptedZeroInput {
		// Some interrupted streams expose an interim promptTokenCount=0 before
		// the final usage event. It is not a complete measurement for a request
		// whose captured body contains semantic input.
		result.InputTokensSource = UsageTokenSourceUnreported
	}
	if result.InputTokensSource != UsageTokenSourceUpstream {
		gross, inputMethodValue := 0, "no_upstream_acceptance"
		includesCache := true
		if accepted && evidence.Input != nil {
			count, ok, err := s.CountGeminiInputFallback(ctx, input)
			if err != nil {
				// Count helper errors are fixed messages; raw provider responses and
				// credentials must never enter settlement diagnostics.
				slog.DebugContext(ctx, "billing.gemini_count_fallback_unavailable", "error", err)
			}
			if ok {
				gross, inputMethodValue = count, "provider_count"
			} else if evidence.Input.Known {
				gross, inputMethodValue = evidence.Input.Tokens, "semantic_tokenizer"
				includesCache = !evidence.Input.LocalTokensExcludeCachedContent
				if calibrated, ok := geminiCalibratedInputEstimate(evidence.Input.CalibrationKey, gross); ok {
					gross, inputMethodValue = calibrated, "validated_calibration"
				}
			} else {
				inputMethodValue = "unavailable_evidence"
			}
		}
		// Cache measurements are already separate in ClaudeUsage. Never invent
		// a discount or subtract the same cached input twice.
		result.Usage.InputTokens = max(0, gross)
		if includesCache {
			result.Usage.InputTokens = max(0, gross-result.Usage.CacheReadInputTokens)
		}
		result.InputTokensSource = UsageTokenSourceEstimated
		result.InputTokensEstimated = true
		result.EstimatedInputTokens = result.Usage.InputTokens
		inputMethod = inputMethodValue
	}
	if result.OutputTokensSource != UsageTokenSourceUpstream {
		output := 0
		outputMethod = "no_upstream_acceptance"
		if accepted && evidence.InterruptedOutputZero {
			output = deliveredOutputTokens(result.DeliveredOutputTokens)
			outputMethod = "delivered_text_before_cancel"
		} else if accepted && evidence.DeliveredOutputZero {
			output = deliveredOutputTokens(result.DeliveredOutputTokens)
			outputMethod = "delivered_output_after_provider_zero"
		} else if accepted {
			output = max(0, evidence.CandidateTokens)
			if evidence.UsageFields&4 != 0 {
				output += max(0, evidence.MeasuredThoughts)
			} else {
				output += max(0, evidence.ThoughtTokens)
			}
			outputMethod = "received_semantic_output"
			if evidence.OutputTruncated {
				outputMethod = "received_semantic_prefix_limit"
			}
		}
		result.Usage.OutputTokens = output
		result.OutputTokensSource = UsageTokenSourceEstimated
	}
	result.GeminiUsageFinalized = true
	accountID := int64(0)
	if input.Account != nil {
		accountID = input.Account.ID
	}
	slog.InfoContext(ctx, "billing.gemini_usage_fallback",
		"account_id", accountID, "request_id", result.RequestID,
		"input_method", inputMethod, "output_method", outputMethod,
		"input_tokens", result.Usage.InputTokens, "output_tokens", result.Usage.OutputTokens)
}
