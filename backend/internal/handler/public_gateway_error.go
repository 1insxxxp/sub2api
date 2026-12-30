package handler

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"sync"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/Wei-Shaw/sub2api/internal/pkg/googleapi"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

const publicGatewayWriterKey = "public_gateway_error_writer"

// PublicGatewayErrorMiddleware wraps the writer before the ops logger observes
// it, so the logger retains the original error and the wire gets a new body.
func PublicGatewayErrorMiddleware(afterIngress bool, settings ...*service.SettingService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if len(settings) > 0 {
			c.Request = c.Request.WithContext(service.WithPublicGatewayErrorSettings(c.Request.Context(), settings[0]))
		}
		original := c.Writer
		writer := &publicGatewayWriter{ResponseWriter: original, context: c, enabled: !afterIngress}
		c.Writer = writer
		c.Set(publicGatewayWriterKey, writer)
		defer func() { c.Writer = original }()
		c.Next()
		writer.finish()
	}
}

type publicGatewayWriter struct {
	gin.ResponseWriter
	context    *gin.Context
	mu         sync.Mutex
	pending    string
	wroteError bool
	enabled    bool
	localError *service.PublicGatewayError
}

func (w *publicGatewayWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// markLocalGatewayError records a terminal error constructed by the gateway.
// Callers must supply a fixed public message or values from a trusted typed error.
func markLocalGatewayError(c *gin.Context, status int, code, message string) {
	value, ok := c.Get(publicGatewayWriterKey)
	if !ok {
		return
	}
	writer, ok := value.(*publicGatewayWriter)
	if !ok {
		return
	}
	writer.mu.Lock()
	defer writer.mu.Unlock()
	writer.localError = &service.PublicGatewayError{Status: status, Code: code, Message: message}
	// An earlier attempt may have left an incomplete frame.
	writer.pending = ""
}

// SSE accepts CR, LF and CRLF, including mixed line endings.
func publicSSEFrameEnd(buffer string) int {
	for i := 0; i < len(buffer); {
		if buffer[i] != '\r' && buffer[i] != '\n' {
			i++
			continue
		}
		next := i + 1
		if buffer[i] == '\r' && next < len(buffer) && buffer[next] == '\n' {
			next++
		}
		if next >= len(buffer) {
			return 0
		}
		switch buffer[next] {
		case '\n':
			return next + 1
		case '\r':
			if next+1 == len(buffer) {
				return 0
			}
			if buffer[next+1] == '\n' {
				return next + 2
			}
			return next + 1
		}
		i = next
	}
	return 0
}

// Gateways arm the public writer after trusted ingress validation has finished.
func PublicGatewayErrorsAfterIngress() gin.HandlerFunc {
	return func(c *gin.Context) {
		if value, ok := c.Get(publicGatewayWriterKey); ok {
			if writer, ok := value.(*publicGatewayWriter); ok {
				writer.enabled = true
			}
		}
		c.Next()
	}
}

func (w *publicGatewayWriter) WriteString(value string) (int, error) {
	return w.Write([]byte(value))
}

func (w *publicGatewayWriter) Write(body []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.enabled {
		if w.Status() >= 400 {
			w.Header().Del("Content-Length")
			_, err := w.ResponseWriter.Write(service.CleanPublicGatewayErrorBody(body))
			return len(body), err
		}
		return w.ResponseWriter.Write(body)
	}
	if w.Status() >= 400 || w.wroteError {
		return len(body), w.writeError(body)
	}
	if !w.isStream() {
		if !w.Written() && strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
			if handled, err := w.writeJSONError(body); handled {
				return len(body), err
			}
		}
		return w.ResponseWriter.Write(body)
	}
	// Buffer only the unfinished frame. Gateway writers may split event and data
	// across writes or flush between them.
	if !w.Written() {
		w.Header().Del("Content-Length")
	}
	w.pending += string(body)
	for {
		boundary := publicSSEFrameEnd(w.pending)
		if boundary == 0 {
			break
		}
		frame := w.pending[:boundary]
		w.pending = w.pending[boundary:]
		if err := w.writeFrame(frame); err != nil {
			return 0, err
		}
	}
	if len(w.pending) > 32<<20 {
		w.pending = ""
		w.wroteError = true
		return 0, w.writeFrame("event: error\ndata: {}\n\n")
	}
	return len(body), nil
}

func (w *publicGatewayWriter) Flush() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.enabled && w.Status() >= 400 && !w.Written() {
		_ = w.writeError(nil)
	}
	w.ResponseWriter.Flush()
}

func (w *publicGatewayWriter) WriteHeaderNow() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.enabled && w.Status() >= 400 && !w.Written() {
		_ = w.writeError(nil)
	}
	w.ResponseWriter.WriteHeaderNow()
}

func (w *publicGatewayWriter) finish() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.enabled && w.Status() >= 400 && !w.Written() {
		_ = w.writeError(nil)
		return
	}
	if strings.HasSuffix(w.pending, "\r") {
		w.pending += "\n"
	}
	if w.pending != "" {
		_ = w.writeFrame(w.pending)
		w.pending = ""
	}
}

func (w *publicGatewayWriter) isStream() bool {
	return strings.HasPrefix(w.Header().Get("Content-Type"), "text/event-stream")
}

func (w *publicGatewayWriter) writeFrame(frame string) error {
	event, payload := parseOpsSSEFrameEnvelope([]byte(frame))
	if local := w.localError; local != nil {
		message := gjson.GetBytes(payload, "error.message").String()
		if message == "" {
			message = gjson.GetBytes(payload, "response.error.message").String()
		}
		if message == local.Message {
			// These terminal frames were constructed by our local error
			// handlers. Keep the protocol envelope, including Responses metadata.
			_, err := w.ResponseWriter.WriteString(frame)
			return err
		}
	}
	upstream, _ := w.context.Get(service.OpsUpstreamStatusCodeKey)
	status, _ := upstream.(int)
	diagnostic := service.PublicGatewayUpstreamDiagnostic(w.context)
	if safe, ok := service.PublicGatewayErrorEventWithUpstreamContext(w.context.Request.Context(), string(event), payload, status, diagnostic); ok {
		frame = "data: " + string(safe) + "\n\n"
		if string(event) == "error" || string(event) == "response.failed" {
			frame = "event: " + string(event) + "\n" + frame
		}
	}
	_, err := w.ResponseWriter.WriteString(frame)
	return err
}

// Asynchronous task APIs can report failure with HTTP 200. Preserve the
// task envelope while replacing its untrusted diagnostic fields.
func (w *publicGatewayWriter) writeJSONError(body []byte) (bool, error) {
	if !gjson.ValidBytes(body) {
		return false, nil
	}
	c := w.context
	root := gjson.ParseBytes(body)
	errorValue := root.Get("error")
	// Batch status is a locally constructed response without an error field.
	// Keep its task metadata when a batch itself has failed.
	if c != nil && strings.HasSuffix(c.FullPath(), "/images/batches/:id") && root.Get("object").String() == "image.batch" && !errorValue.Exists() {
		return false, nil
	}
	if root.Get("status").String() != "failed" && (!errorValue.Exists() || errorValue.Type == gjson.Null) {
		return false, nil
	}
	if w.localError != nil {
		return true, w.writeClassifiedError(*w.localError)
	}
	diagnostic := errorValue.Get("code").String() + " " + service.ExtractUpstreamErrorMessage([]byte(errorValue.Raw))
	for _, key := range []string{"error_message", "failure_reason", "message", "detail"} {
		diagnostic += " " + root.Get(key).String()
	}
	status := int(errorValue.Get("status_code").Int())
	if status == 0 {
		status = int(errorValue.Get("code").Int())
	}
	if status == 0 {
		status = int(root.Get("status_code").Int())
	}
	if status == 0 {
		status = int(root.Get("http_status").Int())
	}
	if upstream := c.GetInt(service.OpsUpstreamStatusCodeKey); upstream >= 400 && upstream <= 599 {
		status = upstream
	}
	public := service.ClassifyPublicGatewayErrorWithUpstreamContext(c.Request.Context(), status, diagnostic, service.PublicGatewayUpstreamDiagnostic(c))
	if root.Get("status").String() != "failed" {
		return true, w.writeClassifiedError(public)
	}
	result := gin.H{
		"status": "failed",
		"error":  gin.H{"code": public.Code, "message": public.Message},
	}
	if c != nil && strings.HasSuffix(c.FullPath(), "/images/tasks/:task_id") && root.Get("object").String() == "image.generation.task" {
		for _, key := range []string{"id", "task_id", "object", "created_at", "completed_at", "expires_at"} {
			if value := root.Get(key); value.Exists() {
				result[key] = value.Value()
			}
		}
		result["http_status"] = public.Status
	}
	safe, _ := json.Marshal(result)
	w.Header().Del("Content-Length")
	_, err := w.ResponseWriter.Write(safe)
	return true, err
}

func (w *publicGatewayWriter) writeError(body []byte) error {
	if w.wroteError {
		return nil
	}
	if w.localError != nil {
		return w.writeClassifiedError(*w.localError)
	}
	upstream, _ := w.context.Get(service.OpsUpstreamStatusCodeKey)
	upstreamStatus, _ := upstream.(int)
	diagnostic := service.ExtractUpstreamErrorMessage(body)
	code := gjson.GetBytes(body, "error.code").String()
	if code == "" {
		code = gjson.GetBytes(body, "code").String()
	}
	errType := gjson.GetBytes(body, "error.type").String()
	// Only expose fixed capability messages, never an upstream response body.
	if w.Status() == http.StatusUnprocessableEntity && errType == "invalid_request_error" && diagnostic == service.OpenAIVideoReadToolUnsupportedMessage {
		return w.writeClassifiedError(service.PublicGatewayError{Status: http.StatusUnprocessableEntity, Code: "video_read_unsupported", Message: service.OpenAIVideoReadToolUnsupportedMessage})
	}
	if diagnostic == "" {
		diagnostic = string(body)
	}
	status := upstreamStatus
	if status == 0 {
		status = w.Status()
	}
	if upstreamStatus == 0 {
		if local, ok := service.PublicLocalGatewayError(w.Status(), code, diagnostic); ok {
			return w.writeClassifiedError(local)
		}
	}
	diagnostic = code + " " + errType + " " + diagnostic
	public := service.ClassifyPublicGatewayErrorWithUpstreamContext(w.context.Request.Context(), status, diagnostic, service.PublicGatewayUpstreamDiagnostic(w.context))
	return w.writeClassifiedError(public)
}

func (w *publicGatewayWriter) writeClassifiedError(public service.PublicGatewayError) error {
	w.wroteError = true
	header := w.Header()
	retryAfter := header.Get("Retry-After")
	requestID, _ := w.context.Request.Context().Value(ctxkey.RequestID).(string)

	for key := range header {
		switch http.CanonicalHeaderKey(key) {
		case "Access-Control-Allow-Origin", "Access-Control-Allow-Credentials", "Access-Control-Expose-Headers", "Vary", "Strict-Transport-Security", "X-Content-Type-Options", "X-Frame-Options", "Referrer-Policy", "Content-Security-Policy", "Permissions-Policy":
		default:
			header.Del(key)
		}
	}
	if requestID != "" {
		header.Set("X-Request-ID", requestID)
	}
	if (public.Status == 429 || public.Status == 503) && numericRetryAfter.MatchString(retryAfter) {
		header.Set("Retry-After", retryAfter)
	}
	header.Set("Content-Type", "application/json; charset=utf-8")
	header.Set("Cache-Control", "no-store")
	var envelope any = gin.H{"error": gin.H{"type": public.Type(), "code": public.Code, "message": public.Message}}
	path := w.context.Request.URL.Path
	switch {
	case strings.HasPrefix(path, "/v1beta/") || strings.HasPrefix(path, "/antigravity/v1beta/"):
		envelope = gin.H{"error": gin.H{"code": public.Status, "status": googleapi.HTTPStatusToGoogleStatus(public.Status), "message": public.Message}}
	case strings.HasSuffix(path, "/messages") || strings.HasSuffix(path, "/messages/count_tokens"):
		envelope = gin.H{"type": "error", "error": gin.H{"type": public.Type(), "message": public.Message}}
	}
	safe, _ := json.Marshal(envelope)
	w.WriteHeader(public.Status)
	_, err := w.ResponseWriter.Write(safe)
	return err
}

var numericRetryAfter = regexp.MustCompile(`^[0-9]{1,9}$`)
