package service

import (
	"encoding/json"
	"regexp"
	"strings"
	"unicode"
)

var publicErrorWord = regexp.MustCompile(`[A-Za-z0-9_]+|[^\x00-\x7f]+`)
var publicErrorContent = regexp.MustCompile(`[A-Za-z0-9]`)
var publicErrorReasonCode = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)
var publicErrorByteLimit = regexp.MustCompile(`(?i)^[0-9]+(?:[kmgt]i?)?b$`)
var publicBrand = regexp.MustCompile(`(?i)\b(?:sixai|ai|api|openai|anthropic|claude|gemini|google|aws|amazon|bedrock|azure|microsoft|cloudflare|deepseek|grok|xai|openrouter)\b`)

// Restrict suffixes to hostnames so diagnostic paths such as thinking.budget_tokens survive.
var publicErrorHost = regexp.MustCompile(`(?i)\b(?:[a-z0-9-]+\.)+(?:com|net|org|cc|app|io|ai|cn|me|dev|xyz|invalid)\b(?::[0-9]+)?`)

// Keep diagnostic vocabulary rather than guessing whether an unfamiliar name is a vendor.
var publicErrorVocabulary = func() map[string]bool {
	words := strings.Fields(`a an the is are was were be been has have had for to of on in from at by with without
		and or but if not no any all only this that it your you must should may can cannot could does do did
		error errors request requests response responses failed failure invalid valid unavailable available
		rejected blocked denied forbidden unauthorized unauthenticated authentication authorization permission
		access account accounts balance credits insufficient quota exhausted depleted exceeded limit limits
		rate limited retry after later please try again too many large long short slow temporarily temporary
		timeout timed out connection disconnected reset closed network server service internal upstream url
		resource resources found unknown unsupported supported required missing malformed value field fields
		parameter parameters argument arguments schema input output token tokens max_tokens budget_tokens
		thinking context window length maximum minimum exceed exceeds capacity model stream streaming
		interrupted incomplete overloaded busy exhausted seconds second minutes minute message messages
		content body type code status key id request_id redacted email invalid_request_error input_tokens
		output_tokens tool tools function call calls number expected provided allowed configured bad
		must contain greater less than equal integer string array object null true false supported
	previous adjust automation_update got none temperature prompt parameters incorrect reached disabled deactivated cyber security
	encrypted decrypted verified verification could range reduce length characters bytes processing instructions
	format empty parsing parse syntax header headers http https json read write eof limit_exceeded
		maximum context_length_exceeded max_output_tokens payload size version policy violation usage
		isn't couldn't don't won't isn't exist exists did does respond time delivery trace credentials
		requested inspect gpt endpoint html executor history original reasoning mode our servers currently
		role roles high risk activity flagged parsed filtering between positive concurrency images safety systems
		canceled unreported platform subpath embeddings voice realtime web search videos groups manifest alpha check`)
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[w] = true
	}
	return m
}()

// These names describe public protocols and client-facing model families in
// locally generated validation errors. Upstream diagnostics still hide them.
var publicLocalErrorVocabulary = func() map[string]bool {
	words := strings.Fields(`billing information simple group effort more once image system custom subscription
		api openai anthropic claude gemini grok codex composite sonnet opus haiku n
		support send full conversation previous_response_id compact`)
	m := make(map[string]bool, len(words))
	for _, word := range words {
		m[word] = true
	}
	return m
}()

// PublicUpstreamMessage cleans public error prose, never protocol codes or rule matching input.
func PublicUpstreamMessage(raw string) string {
	// Keep a useful, fixed recovery hint without exposing provider-specific details.
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(raw)), openAIAccountBoundHistoryMessage) {
		return "This request contains account-bound history or file references. Start a new conversation."
	}
	return cleanPublicErrorMessage(raw, false)
}

func cleanPublicErrorMessage(raw string, local bool) string {
	return cleanPublicErrorText(raw, local, false)
}

// Administrator templates may contain Chinese copy. Raw upstream diagnostics
// retain the restrictive vocabulary filter even when appended to a template.
func cleanPublicGatewayTemplate(raw string) string {
	return cleanPublicErrorText(raw, false, true)
}

func cleanPublicErrorText(raw string, local, template bool) string {
	msg := publicErrorHost.ReplaceAllString(sanitizeUpstreamErrorMessage(raw), "error")
	msg = publicBrand.ReplaceAllStringFunc(msg, func(word string) string {
		if local && publicLocalErrorVocabulary[strings.ToLower(word)] {
			return word
		}
		return "error"
	})
	msg = publicErrorWord.ReplaceAllStringFunc(msg, func(word string) string {
		if template && strings.ContainsFunc(word, func(r rune) bool { return r > unicode.MaxASCII }) {
			return strings.Map(func(r rune) rune {
				if unicode.Is(unicode.Han, r) || strings.ContainsRune("，。！？、；：‘’“”（）【】《》…", r) {
					return r
				}
				return -1
			}, word)
		}
		lower := strings.ToLower(word)
		if publicErrorVocabulary[lower] || strings.Trim(word, "0123456789") == "" ||
			(local && (publicLocalErrorVocabulary[lower] || publicErrorByteLimit.MatchString(word))) {
			return word
		}
		return " "
	})
	msg = strings.Join(strings.Fields(msg), " ")
	if !publicErrorContent.MatchString(msg) && !(template && strings.ContainsFunc(msg, func(r rune) bool { return unicode.Is(unicode.Han, r) })) {
		return "error"
	}
	return msg
}

// CleanPublicGatewayErrorBody filters prose without changing trusted ingress codes or envelopes.
func CleanPublicGatewayErrorBody(body []byte) []byte {
	return cleanPublicErrorBody(body, true)
}

// Filter prose inside structured errors without rewriting machine-readable codes and paths.
func publicUpstreamBody(safe []byte) []byte {
	return cleanPublicErrorBody(safe, false)
}

func cleanPublicErrorBody(safe []byte, local bool) []byte {
	if len(strings.TrimSpace(string(safe))) == 0 {
		return safe
	}
	var value any
	if json.Unmarshal(safe, &value) != nil {
		return []byte(cleanPublicErrorMessage(string(safe), local))
	}
	var visit func(any) bool
	visit = func(v any) bool {
		changed := false
		switch item := v.(type) {
		case map[string]any:
			for k, child := range item {
				if s, ok := child.(string); ok {
					switch strings.ToLower(k) {
					case "error", "message", "detail", "details", "description", "error_description", "reason":
						if strings.EqualFold(k, "reason") && publicErrorReasonCode.MatchString(s) {
							continue
						}
						if cleaned := cleanPublicErrorMessage(s, local); cleaned != s {
							item[k] = cleaned
							changed = true
						}
					}
				} else if visit(child) {
					changed = true
				}
			}
		case []any:
			for _, child := range item {
				if visit(child) {
					changed = true
				}
			}
		}
		return changed
	}
	if s, ok := value.(string); ok {
		value = cleanPublicErrorMessage(s, local)
	} else if !visit(value) {
		return safe
	}
	out, _ := json.Marshal(value)
	return out
}
