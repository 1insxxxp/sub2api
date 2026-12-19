package handler

import (
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	coderws "github.com/coder/websocket"
)

func TestMinimumInputWebSocketFirstTurnSkipsAccount(t *testing.T) {
	runOpenAIResponsesWebSocketUsageLogCase(t, openAIResponsesWSUsageLogCase{
		firstPayload:            `{"type":"response.create","model":"gpt-5.4","input":"hi"}`,
		ingressMode:             service.OpenAIWSIngressModePassthrough,
		accountMinimumInput:     100,
		firstFrameCloseExpected: true,
		closeStatus:             coderws.StatusTryAgainLater,
		closeReason:             "no available account",
	})
}

func TestMinimumInputWebSocketLaterTurnDoesNotReachUpstream(t *testing.T) {
	for _, mode := range []string{service.OpenAIWSIngressModePassthrough, service.OpenAIWSIngressModeDedicated} {
		t.Run(mode, func(t *testing.T) {
			runOpenAIResponsesWebSocketUsageLogCase(t, openAIResponsesWSUsageLogCase{
				firstPayload:            `{"type":"response.create","model":"gpt-5.4","input":"` + strings.Repeat("word ", 150) + `"}`,
				secondPayload:           `{"type":"response.create","model":"gpt-5.4","input":"hi"}`,
				ingressMode:             mode,
				accountMinimumInput:     100,
				secondTurnCloseExpected: true,
				closeReason:             "input below account minimum",
			})
		})
	}
}

func TestMaximumInputWebSocketLaterTurnDoesNotReachUpstream(t *testing.T) {
	for _, mode := range []string{service.OpenAIWSIngressModePassthrough, service.OpenAIWSIngressModeDedicated} {
		t.Run(mode, func(t *testing.T) {
			runOpenAIResponsesWebSocketUsageLogCase(t, openAIResponsesWSUsageLogCase{
				firstPayload:  `{"type":"response.create","model":"gpt-5.4","input":"hi"}`,
				secondPayload: `{"type":"response.create","model":"gpt-5.4","input":"` + strings.Repeat("word ", 150) + `"}`,
				ingressMode:   mode, accountMaximumInput: 100, secondTurnCloseExpected: true,
				closeReason: "input above account maximum",
			})
		})
	}
}
