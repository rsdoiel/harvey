package harvey

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/rsdoiel/repl"
)

// ollamaURL is the server harvey talks to. It is on this machine, so that a
// question is not sent elsewhere.
var ollamaURL = "http://127.0.0.1:11434"

// model is a model installed on the server.
type model struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

// chatRequest is the body of /api/chat.
type chatRequest struct {
	Model    string         `json:"model"`
	Messages []message      `json:"messages"`
	Options  map[string]any `json:"options"`
	Stream   bool           `json:"stream"`
	Think    bool           `json:"think"`
	Truncate bool           `json:"truncate"` // false: refuse a prompt that is too long
	Shift    bool           `json:"shift"`    // false: stop when the window is full
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// chatChunk is a line of the reply. The last one has done and the counts.
type chatChunk struct {
	Message    message `json:"message"`
	Error      string  `json:"error"`
	Done       bool    `json:"done"`
	DoneReason string  `json:"done_reason"`
	tokenUse
}

// tokenUse is what the server counted and timed.
type tokenUse struct {
	PromptTokens   int           `json:"prompt_eval_count"`
	AnswerTokens   int           `json:"eval_count"`
	LoadDuration   time.Duration `json:"load_duration"`
	PromptDuration time.Duration `json:"prompt_eval_duration"`
	AnswerDuration time.Duration `json:"eval_duration"`
}

// models lists what is installed, by name.
func models(ctx context.Context) ([]model, error) {
	resp, err := request(ctx, http.MethodGet, "/api/tags", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var tags struct {
		Models []model `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tags); err != nil {
		return nil, fail(ctx, exitData, err)
	}
	slices.SortFunc(tags.Models, func(a, b model) int { return strings.Compare(a.Name, b.Name) })
	return tags.Models, nil
}

// chat sends req, writes the answer to w as it arrives and returns the last
// line of the reply.
func chat(ctx context.Context, req chatRequest, w io.Writer) (chatChunk, error) {
	var chunk chatChunk
	body, err := json.Marshal(req)
	if err != nil {
		return chunk, err
	}
	resp, err := request(ctx, http.MethodPost, "/api/chat", body)
	if err != nil {
		return chunk, err
	}
	defer resp.Body.Close()
	lines := bufio.NewReader(resp.Body)
	for {
		line, readErr := lines.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			chunk = chatChunk{}
			if err := json.Unmarshal(line, &chunk); err != nil {
				return chunk, fail(ctx, exitData, fmt.Errorf("bad reply: %w", err))
			}
			if chunk.Error != "" {
				return chunk, fail(ctx, exitUnavailable, errors.New(chunk.Error))
			}
			if err := emit(w, chunk.Message.Content); err != nil {
				return chunk, err
			}
			if chunk.Done {
				return chunk, nil
			}
		}
		if readErr != nil {
			return chunk, fail(ctx, exitIO, fmt.Errorf("the reply ended before the answer was complete: %w", readErr))
		}
	}
}

// request calls the server. A reply that is not 200 is an error.
func request(ctx context.Context, method, path string, body []byte) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, ollamaURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, fail(ctx, exitUnavailable, err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fail(ctx, exitUnavailable, err)
	}
	if resp.StatusCode == http.StatusOK {
		return resp, nil
	}
	defer resp.Body.Close()
	return nil, fail(ctx, statusCode(resp.StatusCode), errors.New(serverMessage(resp)))
}

// statusCode is the exit code for an HTTP status.
func statusCode(status int) int {
	switch status {
	case http.StatusNotFound:
		return exitNoInput
	case http.StatusBadRequest:
		return exitData
	}
	return exitUnavailable
}

// serverMessage is what the server said was wrong.
func serverMessage(resp *http.Response) string {
	var reply struct {
		Error string `json:"error"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 8192)).Decode(&reply) != nil || reply.Error == "" {
		return resp.Status
	}
	return reply.Error
}

// interrupted is the error of a call that was stopped.
type interrupted struct{}

func (interrupted) Error() string { return "interrupted" }
func (interrupted) Unwrap() error { return context.Canceled }

// fail makes the error of a call. A call that was stopped says only that.
func fail(ctx context.Context, code int, err error) error {
	if ctx.Err() != nil {
		return repl.WithExitCode(exitTempFail, interrupted{})
	}
	return repl.WithExitCode(code, fmt.Errorf("ollama: %w", err))
}
