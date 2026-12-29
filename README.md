# pinkman

A Go library for deterministic model routing and explicit execution transports. It does not orchestrate agents or execute caller-defined tools.

## Transports

- Responses: GET /models and POST /responses.
- Chat Completions: GET /models and POST /chat/completions.
- OpenCode: explicit executable, directory and expected CLI version; JSON events.

Set the HTTP base URL including the API version (for example https://example.com/v1), protocol, timeout, response size limit, and declared capabilities per model. Missing capability declarations are unknown and rejected for execution. Discovery never performs inference. Each backend refreshes its discovery exactly once per invocation and validates the requested target and capabilities. Catalog dispatches to the registered backend without repeating discovery. Third-party Backend implementations must honor this contract using VerifyTarget; DefaultTargetProvider implementations must verify their explicit default against discovery. Resolver scores are target priorities; explicit backend and model requirements filter candidates rather than adding constant bonuses.

Use Invocation.Messages with RoleUser for plain text. HTTP callers can supply function declarations and receive pending tool calls. For either HTTP protocol, pass Result.Continuation with exactly one tool-result message per pending call. The opaque in-memory continuation preserves native history and rejects a different backend, model or transport. Explicit conversation history is also validated for correlated tool results. Inspect Result.Status before consuming Output.

Streaming is not advertised. HTTP structured output requires an explicit model capability and uses native JSON Schema formats with local validation. External schema references are disabled. OpenCode supports only a single user message through the current adapter, with external tool management. The OpenCode package is built only on Linux and macOS for process-group cancellation. No no-op implementation exists for unsupported platforms.

## Compatibility

| Transport | Text | Caller tools | Structured output | Real endpoint verification |
|---|---|---|---|---|
| Responses | Fixture | Implemented, unverified | Fixture | Pending |
| Chat Completions | Fixture | Implemented, unverified | Fixture | Pending |
| OpenCode | Event fixture | Not supported | Not supported | Pending |

No provider family is assumed compatible. Real CLI versions and endpoints must be verified before release.

## Validation

Run go mod tidy -diff, go test -race ./..., go vet ./..., and go build ./....

### Explicit tool selection

For invocations with declared tools, set `Invocation.ToolChoice` to `ToolChoiceRequired`, `ToolChoiceAuto` or `ToolChoiceNone` to request the corresponding native selection policy. Both HTTP protocols transmit `tool_choice` alongside an optional `OutputFormat`. A completed response without the required tool call, or a call when tools are forbidden, is a protocol error. The caller chooses the policy for each continuation; Pinkman does not retry, switch protocols or remove the output schema to accommodate a provider. Omitting the field leaves the original optional tool-selection behavior unchanged. The command adapter cannot execute declared tools.
