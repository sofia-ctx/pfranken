# Contributing

Use Go 1.25 or later. The CI and release workflows use a maintained Go toolchain.

From a clean clone, run:

```sh
make verify
```

This downloads and verifies modules, checks formatting, builds the plugin, runs
`go vet` and the tests, and checks reachable Go vulnerabilities. If you use
[pre-commit](https://pre-commit.com/), `pre-commit install` enables the optional
formatting check.

Keep the plugin's declarative adapter and structural commands consistent with
the sofia plugin contract. Add tests for changed parsing or architecture rules
and keep the public command examples current.

See [development and releases](docs/development.md) for plugin verification and
release checks.
