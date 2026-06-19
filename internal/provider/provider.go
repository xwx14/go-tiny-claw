package provider

// Provider abstracts LLM API interactions.
type Provider interface {
	Chat(messages []Message) (*Response, error)
}

type Message struct {
	Role    string
	Content string
}

type Response struct {
	Content string
}
