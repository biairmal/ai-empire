# 01: Merge go-service-template's security branch

**What to build:** go-service-template's `main` carries the P0 security fix (`fix/security/TD-01-03-p0-tech-debt`) and go-sdk v0.6.0, so `server` can start from a secure template. This is the owner's own repository and a human merge.

**Blocked by:** None (can start immediately)

**Status:** resolved

- [x] The security branch is reviewed and merged into go-service-template `main`
- [x] go-service-template `main` CI is green on go-sdk v0.6.0
- [x] The merge commit or tag to start from is noted in this ticket

**Start from:** go-service-template `main` at `16094fa0d567d8ed140ecb80779be97ff77274f1`, the merge of [biairmal/go-service-template#41](https://github.com/biairmal/go-service-template/pull/41) (merged by the owner on 2026-11-20). `go.mod` pins `github.com/biairmal/go-sdk v0.6.0`; CI run 44751342924 on that commit passed. No tag covers it (latest tag is `v0.1.0`), so pin the SHA.
