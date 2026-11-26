# Connecting a language model

The language model explains a case and answers questions about its numbered evidence. Settings shows the running protocol, model ID, endpoint, output format and credential source. Configure these at startup in the environment or in the owner-only file passed to `ometsuke -config`. Restart the process to apply a change. Keep the same data directory to retain the ledger.

| `OMETSUKE_LLM_PROVIDER` | API base used by default | Model ID | Credential at that base |
|---|---|---|---|
| `anthropic` | `https://api.anthropic.com` | Defaults to `claude-opus-5-5`; choose an ID your account can access | `ANTHROPIC_API_KEY` |
| `openai-chat` | `https://api.openai.com/v1` | A Chat Completions model ID | `OPENAI_API_KEY` |
| `openai-responses` | `https://api.openai.com/v1` | A Responses model ID | `OPENAI_API_KEY` |
| `gemini` | `https://generativelanguage.googleapis.com/v1beta` | A generateContent model ID, with an optional `models/` prefix | `GEMINI_API_KEY` |
| `ollama` | `http://localhost:11434` | A model already available from that Ollama server, including its tag | Optional on loopback |

For example, start a local OpenAI-compatible model server, give the model the alias `local-assistant`, and add the following to an owner-only configuration file. Set its permissions with `chmod 600` before starting Ometsuke.

```dotenv
OMETSUKE_LLM_PROVIDER=openai-chat
OMETSUKE_LLM_MODEL=local-assistant
OMETSUKE_LLM_BASE_URL=http://127.0.0.1:8080/v1
OMETSUKE_LLM_FORMAT=schema
```

For Ollama, select `ollama` and use the exact model name shown by `ollama list`. For a hosted provider, select its protocol and exact model ID and supply the credential privately. For a gateway, set its HTTPS API base, select the protocol it exposes and use `OMETSUKE_LLM_API_KEY` for its credential. Include the API version when the endpoint requires it. Ometsuke appends the operation path. A custom HTTPS gateway needs its dedicated key. Loopback endpoints can run without one when the provider is selected explicitly.

Use `schema` when the endpoint accepts a response schema. `json` requests a JSON object on protocols with that feature, and `prompt` includes the schema in the instructions for text-only endpoints. All three modes require a single JSON object with the expected fields and valid local evidence references. Tool calls, refusals and truncated responses cannot authorize an action. Compatibility depends on the endpoint implementing the selected protocol and the model following that output contract. [Anthropic Messages](https://platform.claude.com/docs/en/api/messages/create) · [Chat Completions](https://platform.openai.com/docs/api-reference/chat/create) · [Responses](https://platform.openai.com/docs/api-reference/responses/create) · [Gemini](https://ai.google.dev/api/generate-content) · [Ollama](https://docs.ollama.com/api/chat)

For DeepSeek, select `openai-chat`, set the base to `https://api.deepseek.com`, use model ID `deepseek-flash`, and select `json`. Supply the provider credential privately as `OMETSUKE_LLM_API_KEY`. A live lab request checked a cited answer to one synthetic event. [DeepSeek API](https://api-docs.deepseek.com/) · [JSON output](https://api-docs.deepseek.com/guides/json_mode/) · [Lab results](research/lab-validation-v0.1.0.md)

The daily budget tracks estimated spending from reported usage or a fallback allowance. Unknown model IDs use the highest input and output rates in Ometsuke's price table. Check the provider's billing controls for a financial limit. The graph's calibrated judge is configured separately and keeps its pinned model and version. [Operations](operations.md) · [Decision models](research/decision-models.md)
