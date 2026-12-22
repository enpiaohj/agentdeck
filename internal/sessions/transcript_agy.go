package sessions

import (
	"encoding/json"
	"strings"
)

// agyTranscript reads an Antigravity CLI conversation from its
// transcript_full.jsonl, deduplicating rewritten steps by step_index while
// preserving order.
func agyTranscript(path string, keep func([]byte) bool, add func(bool, Part) bool) error {
	var order []agyTranscriptStep
	atIndex := map[int]int{}
	_, err := scanAt(path, 0, nil, func(b []byte, _, _ int64) bool {
		if keep != nil && !keep(b) {
			return true
		}
		var step agyTranscriptStep
		if json.Unmarshal(b, &step) != nil {
			return true
		}
		if step.Step != nil {
			if idx, seen := atIndex[*step.Step]; seen {
				order[idx] = step
				return true
			}
			atIndex[*step.Step] = len(order)
		}
		order = append(order, step)
		return true
	})
	if err != nil {
		return err
	}
	for _, step := range order {
		for _, p := range agyParts(step) {
			if !add(p.Role != "assistant", p) {
				return nil
			}
		}
	}
	return nil
}

func agyParts(step agyTranscriptStep) []Part {
	switch step.Type {
	case "USER_INPUT":
		if step.Source != "USER_EXPLICIT" {
			return nil
		}
		text := agyUserText(step.Content)
		if text == "" {
			return nil
		}
		return []Part{textPart("user", text)}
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
