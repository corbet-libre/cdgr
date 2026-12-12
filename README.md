# cdgr

Dagger adapter for ccid. **Dormant scaffold**: kept ready in case Dagger is
needed; the execution layer of choice is currently moon.

cdgr is not an official Dagger product. "Dagger" is a product of Dagger Inc.

## Role

ccid is the stable CI layer. Repos never call Dagger directly: ccid runs a
cdgr module by remote reference (`dagger call -m <cdgr ref>/<module> …`).
cdgr provides environments and caching; the checks themselves are defined
once in the repo manifest and the ccid policy, and passed in.

The module is `rust`. Its entry point is `run`. It takes the source directory
(`--source`, default `/`), the check commands (`--commands`), the toolchain
image (`--image`, default `rust:1`) and a cache namespace (`--ns`). It runs
each command through `sh -c` in a container and returns their output.

## Layout

| Path | Content |
|---|---|
| `rust/` | Rust environment module, written with the Go SDK: toolchain image, cargo registry and target cache volumes, runs the given check commands |
| `policy/` | Shared settings (planned); currently only its `README.md` |
| `.ci/` | ccid manifest (`ccid.toml`) and the generated job manifest (`jobs.json`) |
| `.forgejo/workflows/ci.yml` | Generated Forgejo Actions workflow; edit `.ci/ccid.toml` instead |
| `.prototools` | Pins moon `2.4.6` |

TypeScript and Python modules follow the same pattern when needed.

## CI

The manifest defines the check `verify`: `gofmt -l rust/` must print nothing.
One job, also named `verify`, runs on Forgejo with runner label `linux`, on
manual dispatch, through `ccid:run-declared-checks`.
The Dagger module is not run by CI; it is a dormant scaffold.

## Status

| Item | State |
|---|---|
| Org, remotes, licence | Org `corbet-libre`; remotes on Forgejo, GitHub, GitLab, Bitbucket; licence LGPL-3.0-or-later (see `LICENSE.md`) |
| Dagger engine | `v0.21.10` (see `rust/dagger.json`) |
| SDK language | Go |
| Generated SDK files | Not committed; run `dagger develop` inside a module to generate them |

## Licence

LGPL-3.0-or-later. The full text is in `LICENSE.md`.
