package sessions

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/tidwall/gjson"
)

type agyLineSpan struct {
	from int64
	to   int64
}

// agyTranscript reads an Antigravity CLI conversation from its
// transcript_full.jsonl using two-pass byte-offset deduplication:
// pass 1 records only (step_index, byte range) with zero full JSON decoding so
// rewritten steps replace earlier lines in place; pass 2 streams only winning
// lines with a single reusable buffer, applying keep before JSON unmarshaling
// and stopping immediately when add returns false.
func agyTranscript(path string, keep func([]byte) bool, add func(bool, Part) bool) error {
	var spans []agyLineSpan
	atIndex := map[int]int{}
	_, err := scanAt(path, 0, nil, func(b []byte, from, to int64) bool {
		span := agyLineSpan{from: from, to: to}
		if si := gjson.GetBytes(b, "step_index"); si.Type == gjson.Number {
			idxKey := int(si.Int())
			if pos, seen := atIndex[idxKey]; seen {
				spans[pos] = span
				return true
			}
			atIndex[idxKey] = len(spans)
		}
		spans = append(spans, span)
		return true
	})
	if err != nil {
		return err
	}
	if len(spans) == 0 {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	var buf []byte
	for _, span := range spans {
		n := span.to - span.from
		if n <= 0 || n > maxLine {
			continue
		}
		if cap(buf) < int(n) {
			buf = make([]byte, n)
		} else {
			buf = buf[:n]
		}
		if _, err := f.ReadAt(buf, span.from); err != nil && err != io.EOF {
			return err
		}
		line := bytes.TrimSpace(buf)
		if len(line) == 0 || (keep != nil && !keep(line)) {
			continue
		}
		var step agyTranscriptStep
		if json.Unmarshal(line, &step) != nil {
			continue
		}
		for _, p := range agyParts(step) {
			if !add(p.Role != "assistant", p) {
				return nil
			}
		}
	}
	return nil
}

func agyMediaLabel(m agyMedia) string {
	mime := strings.TrimSpace(m.MimeType)
	if mime == "" {
		return "[image]"
	}
	if strings.HasPrefix(strings.ToLower(mime), "image/") {
		return "[image: " + mime + "]"
	}
	return "[media: " + mime + "]"
}

func agyMentionsExitCode(s string) bool {
	lower := strings.ToLower(s)
	return strings.Contains(lower, "exited with code") ||
		strings.Contains(lower, "exit code") ||
		strings.Contains(s, "退出码")
}

func agyParts(step agyTranscriptStep) []Part {
	switch step.Type {
	case "USER_INPUT":
		if step.Source != "USER_EXPLICIT" {
			return nil
		}
		var parts []Part
		if text := agyUserText(step.Content); text != "" {
			parts = append(parts, textPart("user", text))
		}
		for _, m := range step.Media {
			parts = append(parts, Part{Role: "user", Kind: "image", Text: agyMediaLabel(m)})
		}
		return parts
	case "PLANNER_RESPONSE":
		if step.Source != "MODEL" {
			return nil
		}
		model := strings.TrimSpace(step.Model)
		var parts []Part
		if t := strings.TrimSpace(step.Thinking); t != "" {
			parts = append(parts, Part{Role: "assistant", Kind: "thinking", Text: t, Model: model})
		}
		if t := strings.TrimSpace(step.Content); t != "" {
			p := textPart("assistant", t)
			p.Model = model
			parts = append(parts, p)
		}
		for _, tc := range step.ToolCalls {
			parts = append(parts, Part{Role: "assistant", Kind: "tool_use", Name: tc.Name, Text: pretty(tc.Args), Model: model})
		}
		return parts
	case "GENERIC":
		var chunks []string
		if t := strings.TrimSpace(step.Content); t != "" {
			chunks = append(chunks, t)
		}
		if t := strings.TrimSpace(step.Error); t != "" {
			chunks = append(chunks, t)
		}
		if step.ExitCode != nil && *step.ExitCode != 0 {
			joined := strings.Join(chunks, "\n")
			if !agyMentionsExitCode(joined) {
				chunks = append(chunks, "[exit code: "+strconv.Itoa(*step.ExitCode)+"]")
			}
		}
		for _, m := range step.Media {
			chunks = append(chunks, agyMediaLabel(m))
		}
		if len(chunks) == 0 {
			return nil
		}
		return []Part{{Role: "tool", Kind: "tool_result", Text: strings.Join(chunks, "\n")}}
	case "CHECKPOINT":
		if t := strings.TrimSpace(step.Content); t != "" {
			return []Part{{Role: "user", Kind: "context", Text: t}}
		}
		return nil
	default:
		return nil
	}
}
