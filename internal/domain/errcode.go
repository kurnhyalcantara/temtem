package domain

// Business error codes and the client-facing code shown with them. They are
// plain strings so the domain stays pure; the usecase and validator attach
// them to apperrors with WithBiz, and the delivery layer resolves their title and
// description from the error catalog (repository.NewErrorCatalog).
const (
	ErrCodeExampleNotFound = "ERR-EXAMPLE-001"
	ErrCodeBadRequest      = "ERR-REQUEST-001"

	// ClientBack is the code_client sent with business errors: the client
	// stays on the current screen and shows the message.
	ClientBack = "01"
)
