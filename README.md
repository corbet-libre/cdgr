# cdgr

Dagger adapter for ccid. **Dormant scaffold**: kept ready in case Dagger is
needed; the execution layer of choice is currently moon (see the CI/CD
decision memo in the brain, `todo/active/forge-resilience/CI-CD-DECISION-MEMO.md`).

cdgr is not an official Dagger product. "Dagger" is a product of Dagger Inc.

## Role

ccid is the stable CI layer. Repos never call Dagger directly: ccid runs a
cdgr module by remote reference (`dagger call -m <cdgr ref>/<module> …`).
cdgr provides environments and caching; the checks themselves are defined
once in the repo manifest and the ccid policy, and passed in.

## Layout

| Path | Content |
|---|---|
| `rust/` | Rust environment: toolchain image, cargo registry and target cache volumes, runs the given check commands |
| `policy/` | Shared settings (toolchain image references, cache volume naming, profiles) |

TypeScript and Python modules follow the same pattern when needed.

## Status

| Item | State |
|---|---|
| Org, remotes, licence | Org `corbet-libre`; remotes on Forgejo, GitHub, GitLab, Bitbucket; licence LGPL-3.0-or-later (see `LICENSE.md`) |
| SDK language | Go (proposed) |
| Generated SDK files | Not committed; run `dagger develop` inside a module to generate them |

## Licence

LGPL-3.0-or-later. The full text is in `LICENSE.md`.
