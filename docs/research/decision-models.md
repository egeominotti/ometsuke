# Decision models: jev and d1-ultra

Ometsuke asks a "judge" for a probability at some nodes of its decision graph. Two judges must be supported: jev (TypeSafe) and d1-ultra (Liquid AI). Both are decision models: they score a question against supplied evidence and return probabilities, not prose. Neither is an LLM.

Everything below comes from web searches on 2026-11-25. **No official API documentation of either was read.** Vendor claims are marked as claims.

## jev (TypeSafe)

- **Access:** HTTP API; the default base URL reported by integrations is `https://api.typesafe.ai` ([LangChain provider page](https://docs.langchain.com/oss/javascript/integrations/providers/typesafe)).
- **Output:** a choice with the probability of each option and a separate confidence value; yes/no answers come back without a separate confidence field ([Vercel guide](https://vercel.com/i/jev-probabilities-and-thresholds)).
- **Versions:** integrations pin `jev-1.13.0` so tuned thresholds stay valid, with `jev-latest` as a moving alias ([Pipecat reference](https://docs.pipecat.ai/api-reference/server/classifiers/jev)). Liquid AI's announcement compares against Jev 1.14, so a newer version exists.
- **Calibration, independent:** one write-up found Jev's choice answers about as well calibrated as a temperature-scaled logistic regression on a 7-intent slice, and its yes/no answers underconfident on true cases ([Towards Data Science](https://towardsdatascience.com/scikit-learn-matched-or-beat-jevs-calibration-on-banking77)).
- **Not published:** model size, training data, architecture.

## d1-ultra (Liquid AI)

- **Released:** 15 October 2026 ([Liquid AI blog](https://www.liquid.ai/blog/d1-ultra)).
- **What it does:** takes text, images or both, plus one or more questions, and returns probability-based answers. It answers the same three question types as the earlier d1. The search did not surface what those three types are.
- **Access:** the Liquid AI API, and OpenRouter with Liquid as the only provider. The dated model ID seen on OpenRouter is `d1-ultra-20261015` ([OpenRouter listing](https://openrouter.ai/liquid/d1-ultra)).
- **API shape, sources disagree:** OpenRouter's listing says it runs on its own Decisions API, not the OpenAI-compatible chat endpoint. Some resellers describe OpenAI-style access. Check Liquid's own documentation before writing the client.
- **Limits and price:** 32,768-token context window; billed on input tokens only, at $0.042 per million.
- **Weights:** not published, so it cannot run on the host. Entries sent to it leave the machine, as with jev.
- **Claim (Liquid AI, unverified):** outperforms Jev 1.14 on all tasks of its own 112-evaluation suite and leads a third-party decision index.

## Consequences for Ometsuke

- **One interface, two clients.** A question plus evidence goes in; a probability per answer comes out. The question types each judge supports must be mapped onto that interface once their documentation has been read.
- **Thresholds belong to a judge and a version.** A graph revision records which judge and version its thresholds were tuned on. Changing either requires replaying recorded events and comparing the answers before the thresholds are trusted.
- **Measure, do not assume.** Neither vendor's calibration claims were tested on kernel events. The replay comparison on our own recorded cases decides which judge to use.
- **Evidence must fit.** d1-ultra's 32,768-token window caps how many ledger entries can accompany a question.
- **Both are remote.** Screening and redaction apply before anything is sent to either.
