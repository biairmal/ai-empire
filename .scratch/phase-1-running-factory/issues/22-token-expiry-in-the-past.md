# 22: Refuse a GitHub token expiry date in the past

**What to build:** The expiry date picker in the Repositories dialog accepts past dates, and `POST /v1/credentials` stores them. A token that has already expired should not be stored with that date by mistake.

**Blocked by:** 04

**Status:** needs-triage

- [ ] The date picker's earliest date is today
- [ ] The server refuses an `expires_at` in the past with a 400 on `expires_at`
