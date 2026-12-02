# Subscription token for personal projects only, API key for client projects

Anthropic's docs allow a `claude setup-token` token for scripts, but say subscription sign-in is for ordinary individual use and that products and services should use API keys; Pro/Max fall under the Consumer Terms, and nothing there clearly permits paid client work (checked 2026-12-02). So a `model_subscription` credential may only be used by projects with no client, and is capped at one worker running at a time on that credential; every client project uses a `model_api_key` credential under the Commercial Terms. This trades some cost on client work for keeping the owner's personal account out of enforcement risk.

This supersedes EX-3 and CO-4 of the 2026-11-15 requirements, which let every worker use the subscription and paused the whole queue at the usage limit; `docs/product.md` carries the new wording.

## Consequences

- The parallel cap lives on the credential, not the machine, so the claim query must check it.
- Re-check Anthropic's terms before lifting the cap: the policy on subscription use with headless Claude Code was still changing in 2026.
