# policy

Shared settings for all cdgr modules (planned): toolchain image references,
cache volume naming, build profiles. Mirrors the ccid build policy so both
backends (moon and Dagger) run identical checks.

The folder currently holds only this README. The cache volume names are still
set in the modules: `rust/main.go` uses `cdgr-cargo-registry` and
`cdgr-target-<ns>`.
