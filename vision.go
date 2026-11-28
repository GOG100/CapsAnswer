package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const PROMPT = `You are looking at a screenshot. Find the multiple-choice question on it ` +
	`(it may be Hebrew, English, or a mix, and may be right-to-left). Solve it.

Return ONLY JSON, no markdown:
{"found": true, "answers": [<1-based option indices, in the order the options appear on screen>]}

Rules:
- "answers" holds the option NUMBER(S), not the option text.
- Single-answer question -> exactly one index.
- Multi-select ("choose all that apply") -> every correct index, ascending.
- If no multiple-choice question is visible -> {"found": false, "answers": []}`

var retryStatus = map[int]bool{429: true, 500: true, 502: true, 503: true, 504: true}
var fatalStatus = map[int]bool{401: true, 403: true}

const maxAttempts = 3

type httpError struct {
	Status int
	Body   string
}

func (e *httpError) Error() string { return fmt.Sprintf("HTTP %d %s", e.Status, e.Body) }

func callModel(s *Settings, model, prompt, b64 string) (string, error) {
	body, err := json.Marshal(map[string]any{
		"model":       model,
		"temperature": 0,
		"messages": []map[string]any{{
			"role": "user",
			"content": []map[string]any{
				{"type": "text", "text": prompt},
				{"type": "image_url", "image_url": map[string]string{
					"url": "data:image/jpeg;base64," + b64, "detail": "high"}},
			},
		}},
	})
	if err != nil {
		return "", err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.APIKey)
	req.Header.Set("User-Agent", "capsanswer/2.0-go")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	payload, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		cut := len(payload)
		if cut > 300 {
			cut = 300
		}
		return "", &httpError{resp.StatusCode, string(payload[:cut])}
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return "", err
	}
	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("no choices returned")
	}
	var text string
	if json.Unmarshal(parsed.Choices[0].Message.Content, &text) == nil {
		return strings.TrimSpace(text), nil
	}
	return "", fmt.Errorf("unexpected content shape")
}

func askVision(s *Settings, b64 string) string {
	prompt := PROMPT
	if s.ExtraInstr != "" {
		prompt += "\n" + s.ExtraInstr
	}
	for _, model := range append([]string{s.Model}, s.Fallbacks...) {
		for attempt := 1; attempt <= maxAttempts; attempt++ {
			raw, err := callModel(s, model, prompt, b64)
			if err == nil {
				if raw == "" {
					logf("%s returned empty; next model", model)
					break
				}
				return raw
			}
			he, ok := err.(*httpError)
			if !ok {
				logf("%s attempt %d: %v", model, attempt, err)
				if attempt < maxAttempts {
					time.Sleep(time.Duration(1<<attempt) * time.Second)
				}
				continue
			}
			if s.Debug {
				logf("%s attempt %d -> %d %s", model, attempt, he.Status, he.Body)
			} else {
				logf("%s attempt %d -> HTTP %d", model, attempt, he.Status)
			}
			if fatalStatus[he.Status] {
				return ""
			}
			if !retryStatus[he.Status] {
				break
			}
			if attempt < maxAttempts {
				if he.Status == 429 {
					time.Sleep(6 * time.Second)
				} else {
					time.Sleep(time.Duration(1<<attempt) * time.Second)
				}
			}
		}
		logf("exhausted %s", model)
	}
	return ""
}

const maxAnswers = 9

var (
	fenceRe = regexp.MustCompile("(?m)^```(?:json)?|```$")
	objRe   = regexp.MustCompile(`(?s)\{.*\}`)
)

func parseReply(raw string) []int {
	clean := strings.TrimSpace(fenceRe.ReplaceAllString(raw, ""))
	var data struct {
		Found   bool          `json:"found"`
		Answers []json.Number `json:"answers"`
	}
	if err := json.Unmarshal([]byte(clean), &data); err != nil {
		m := objRe.FindString(clean)
		if m == "" {
			return nil
		}
		if err := json.Unmarshal([]byte(m), &data); err != nil {
			return nil
		}
	}
	if !data.Found {
		return nil
	}
	var out []int
	for _, n := range data.Answers {
		if v, err := strconv.Atoi(n.String()); err == nil && v >= 1 && v <= 9 {
			out = append(out, v)
			if len(out) >= maxAnswers {
				break
			}
		}
	}
	return out
}
