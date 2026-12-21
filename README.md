# pfranken — a sofia plugin for Pragmatic FrankenPHP

A [sofia](https://github.com/sofia-ctx/sofia) plugin that gives `sf` first-class, structural tools for the [Pragmatic FrankenPHP](https://github.com/k2gl/pragmatic-franken) stack — Symfony 8 + Doctrine 3 + FrankenPHP, Vertical Slices / CQRS / DDD.

## Install

```sh
sf plugin install https://github.com/sofia-ctx/pfranken   # requires sf >= 0.14
```

`sf` fetches the prebuilt binary for your OS/arch from this repo's release, verified against `checksums.txt`. No build step, no toolchain.

## What you get

Run from inside a Pragmatic FrankenPHP project (root found by walking up to `composer.json`, or pass `--root`):

```sh
# Structural readers (parse Doctrine/Symfony/CQRS via a PHP parser):
sf pfranken schema <Entity>     # table schema from #[ORM\...] attributes, offline
sf pfranken routes              # HTTP route map from #[Route] + #[IsGranted], offline
sf pfranken slice <Feature>     # a vertical slice: message → handler → result → controller
sf pfranken messages            # the CQRS bus: message → handler → result
sf pfranken glossary            # domain vocabulary per bounded context
sf pfranken usages <Symbol>     # where a symbol is used, grouped by context & layer

# Zero-code, layer-aware (the declarative adapter half):
sf pfranken layers              # the declared layers
sf pfranken grep <pattern>      # tree search, hits grouped by architectural layer
sf pfranken refs <symbol>       # who defines/uses a symbol, grouped by layer
```

The last three are generic `sf` readers scoped to the project and grouped by the layer map the adapter declares (`src/Context/<Ctx>/<segment>` → layer). They work even if the binary can't run; the structural readers need the fetched binary.

## How it's built

Version 0.3 uses Sofia SDK 0.21 and requires Go 1.26 or later to build from
source. The updated PHP parser supports PHP 8.5 syntax, including property
hooks and promoted constructor properties.

This plugin is a **hybrid**: a declarative `adapter:` block (root markers, `php` extension, the layer map — matching a Pragmatic FrankenPHP `AGENTS.md` directory map) plus an `exec:` binary that carries the Doctrine/Symfony/CQRS parsers. This repo is the binary's source: a self-contained Go module (`github.com/sofia-ctx/pfranken`) that imports sofia's public Go SDK (`github.com/sofia-ctx/sofia/pkg/...` — `php`, `matcher`, `walker`, `codectx`, `toon`, `emit`, `cliflags`, `strdist`) for PHP parsing and the shared CLI/output plumbing.

```sh
go build ./cmd/pfranken
go test ./...
```

`PFRANKEN_ROOT` is an optional env escape hatch for pinning the project root; `--root` and sofia's session root always win.

## Releasing

Push a semver tag and CI builds and publishes the binaries to this repo's own releases — no cross-repo token needed, just the default `GITHUB_TOKEN`:

```sh
git tag vX.Y.Z
git push origin vX.Y.Z
```

`.github/workflows/release.yml` runs `goreleaser release --clean` per `.goreleaser.yaml`, producing `pfranken_<os>_<arch>` + `checksums.txt` for linux/darwin × amd64/arm64, matching the `release.asset` template in `plugin.yaml`.

## Authoring your own adapter

The `adapter:` block here is a worked example of the sofia Tier-1 adapter format — copy it, change `root_markers`/`ext`/`layers` for your stack, and `sf plugin install` it (zero code, no binary needed). See the [sofia adapter docs](https://github.com/sofia-ctx/sofia/blob/main/docs/adapters.md).

## Development

Run `make verify` before opening a pull request. See [contributing](CONTRIBUTING.md)
and [development and release checks](docs/development.md).

## License

Apache-2.0. See [LICENSE](LICENSE).
