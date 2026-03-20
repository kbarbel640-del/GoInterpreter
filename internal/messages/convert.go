// convert.go handles conversion between internal message format
// and OpenAI API message format.
package messages

// ToOpenAIMessages converts internal messages to the OpenAI API format.
// Handles special cases like tool results and multi-part content.
func ToOpenAIMessages(msgs []Message) []map[string]interface{} {
	// TODO: Implement conversion:
	// - Map Role to OpenAI role strings
	// - Handle tool_calls format
	// - Handle tool result messages
	// - Merge consecutive same-role messages if needed
	return nil
}

// FromOpenAIResponse converts an OpenAI API response to internal Message format.
func FromOpenAIResponse(response map[string]interface{}) (*Message, error) {
	// TODO: Parse OpenAI response into Message struct
	return nil, nil
}
