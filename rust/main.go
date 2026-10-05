// Rust environment for ccid checks: toolchain, shared caches, given commands.
package main

import (
	"context"
	"strings"

	"dagger/rust/internal/dagger"
)

type Rust struct{}

// Run executes the check commands passed in by ccid, one per entry, in a
// warm Rust environment. Commands come from the repo manifest; cdgr does not
// define them.
func (m *Rust) Run(
	ctx context.Context,
	// +defaultPath="/"
	source *dagger.Directory,
	// Commands, e.g. "cargo clippy --workspace -- -D warnings".
	commands []string,
	// +default="rust:1"
	image string,
	// Cache namespace, usually the repo identity from the ccid catalog.
	ns string,
) (string, error) {
	c := dag.Container().From(image).
		WithMountedCache("/usr/local/cargo/registry", dag.CacheVolume("cdgr-cargo-registry")).
		WithMountedCache("/target", dag.CacheVolume("cdgr-target-"+ns)).
		WithEnvVariable("CARGO_TARGET_DIR", "/target").
		WithDirectory("/src", source, dagger.ContainerWithDirectoryOpts{Exclude: []string{"target", ".git"}}).
		WithWorkdir("/src")
	var out strings.Builder
	for _, cmd := range commands {
		c = c.WithExec([]string{"sh", "-c", cmd})
		s, err := c.Stdout(ctx)
		if err != nil {
			return out.String(), err
		}
		out.WriteString(s)
	}
	return out.String(), nil
}
