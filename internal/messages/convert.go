// convert.go handles conversion between internal message format and OpenAI API format.
package messages

import (
	"encoding/json"
	"fmt"
)

// ToOpenAIMessages converts internal messages to the OpenAI /chat/completions format.
// Handles tool_calls (assistant) and tool results.
func ToOpenAIMessages(msgs []Message) []map[string]interface{} {
	out := make([]map[string]interface{}, 0, len(msgs))

	for _, m := range msgs {
		entry := map[string]interface{}{
			"role": string(m.Role),
		}

		if m.Content != "" {
			entry["content"] = m.Content
		} else {
			entry["content"] = nil
		}

		if len(m.ToolCalls) > 0 {
			calls := make([]map[string]interface{}, len(m.ToolCalls))
			for i, tc := range m.ToolCalls {
				calls[i] = map[string]interface{}{
					"id":   tc.ID,
					"type": tc.Type,
					"function": map[string]interface{}{
						"name":      tc.Function.Name,
						"arguments": tc.Function.Arguments,
					},
				}
			}
			entry["tool_calls"] = calls
		}

		if m.ToolCallID != "" {
			entry["tool_call_id"] = m.ToolCallID
		}

		out = append(out, entry)
	}

	return out
}

// FromOpenAIResponse converts an OpenAI /chat/completions response choice message
// into our internal Message format.
// The input should be the "message" object from a single choice.
func FromOpenAIResponse(response map[string]interface{}) (*Message, error) {
	roleRaw, ok := response["role"].(string)
	if !ok {
		return nil, fmt.Errorf("missing or invalid 'role' in response")
	}

	msg := &Message{
		Role: Role(roleRaw),
	}

	if content, ok := response["content"].(string); ok {
		msg.Content = content
	}

	if rawCalls, ok := response["tool_calls"].([]interface{}); ok {
		for _, rawCall := range rawCalls {
			callMap, ok := rawCall.(map[string]interface{})
			if !ok {
				continue
			}
			tc := ToolCall{
				ID:   strVal(callMap, "id"),
				Type: strVal(callMap, "type"),
			}
			if fnMap, ok := callMap["function"].(map[string]interface{}); ok {
				tc.Function = Function{
					Name:      strVal(fnMap, "name"),
					Arguments: strVal(fnMap, "arguments"),
				}
			}
			msg.ToolCalls = append(msg.ToolCalls, tc)
		}
	}

	if tid, ok := response["tool_call_id"].(string); ok {
		msg.ToolCallID = tid
	}

	return msg, nil
}

// MarshalJSON serializes a Message to JSON, omitting zero-value fields.
func (m Message) MarshalJSON() ([]byte, error) {
	type Alias Message
	return json.Marshal(struct {
		Role       string     `json:"role"`
		Content    string     `json:"content,omitempty"`
		ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
		ToolCallID string     `json:"tool_call_id,omitempty"`
	}{
		Role:       string(m.Role),
		Content:    m.Content,
		ToolCalls:  m.ToolCalls,
		ToolCallID: m.ToolCallID,
	})
}

func strVal(m map[string]interface{}, key string) string {
	v, _ := m[key].(string)
	return v
}
