package openai

import (
	"fmt"

	"github.com/jmeiracorbal/pinkman"
)

// Only fixed diagnostic descriptions are included. Provider payloads, tool
// arguments, credentials and model-generated strings must never enter errors.
func protocolError(reason string) error {
	return fmt.Errorf("openai: %s: %w", reason, pinkman.ErrProtocol)
}
