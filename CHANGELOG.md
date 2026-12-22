# Changelog

## Unreleased

- Normalize execution and model-specific capability declarations.
- Add explicit Responses and Chat Completions transports.
- Separate OpenCode event parsing from stderr.
- Breaking API: replace Invocation.Input with Messages, and explicitly configure protocol, limits and model capabilities.
- Add native HTTP structured output and schema validation for output and tool arguments. Live compatibility and complete integration coverage remain pending.

- Bind continuations to their original target and verify correlated tool results.
- Centralize execution validation in the backend contract, compile schemas once per invocation, and simplify deterministic ranking.
- Remove unused streaming capability and unsupported-platform process stub.
