# 05: Model credentials and the subscription rule

**What to build:** The owner stores a model credential as a subscription token or an API key and sets it as a project's default. A subscription credential can only be used by a project with no client (ADR 0003).

**Blocked by:** 04

**Status:** ready-for-agent

- [ ] `model_subscription` credentials can be created per project or tenant; `model_api_key` and `github_token` credentials per project or client, never tenant
- [ ] A project can use only its own credentials, its client's, or (with no client) a tenant subscription; another client's credential is refused
- [ ] Attaching a `model_subscription` credential to a project with a client is refused with a clear message
- [ ] Moving a project under a client while it uses a subscription credential is refused
- [ ] S1 tests cover both refusals, the scope rules and a cross-client credential being refused
