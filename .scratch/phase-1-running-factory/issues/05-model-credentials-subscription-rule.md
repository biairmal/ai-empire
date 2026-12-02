# 05: Model credentials and the subscription rule

**What to build:** The owner stores a model credential as a subscription token or an API key and sets it as a project's default. A subscription credential can only be used by a project with no client (ADR 0003).

**Blocked by:** 04

**Status:** ready-for-agent

- [ ] Credential kinds `model_subscription` and `model_api_key` can be created per project or tenant
- [ ] Attaching a `model_subscription` credential to a project with a client is refused with a clear message
- [ ] Moving a project under a client while it uses a subscription credential is refused
- [ ] S1 tests cover both refusals
