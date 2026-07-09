# pfranken — a sofia Tier-1 adapter for Pragmatic FrankenPHP

A zero-code [sofia](https://github.com/sofia-ctx/sofia) **Tier-1 adapter** that teaches `sf` the conventions of the [Pragmatic FrankenPHP](https://github.com/k2gl/pragmatic-franken) stack — Symfony 8 + Doctrine 3 + FrankenPHP, Vertical Slices / CQRS / DDD — so its project tools become layer-aware on any project built on that starter.

It is a **reference adapter**: a single declarative `plugin.yaml` (`adapter:` block, no executable) that the `sf` host interprets in-process. Nothing to compile.

## Install

```sh
sf plugin install https://github.com/sofia-ctx/pfranken
```

## What you get

Run from inside a Pragmatic FrankenPHP project (root is found by walking up to `composer.json`, or pass `--root`):

```sh
sf pfranken layers                 # list the declared layers
sf pfranken layers src/Context/Sales/Features/CloseDeal/Application/CloseDealHandler.php
                                   # → Features
sf pfranken grep DealRepository    # tree search, hits grouped by architectural layer
sf pfranken refs DealStage         # who defines/uses a symbol, grouped by layer
```

`grep`/`refs` here are the generic `sf` readers scoped to the project (`ext: php`) and grouped by the layer each hit falls in — the layer map below.

## The conventions it encodes

```yaml
root_markers: [composer.json]      # project root
ext: [php]
layers:                            # first match wins; mirrors the src/Context/<Ctx>/<segment> layout
  Features        src/Context/*/Features/**        # the vertical slice (Application, EntryPoint, Domain, Infrastructure)
  Entity          src/Context/*/Entity/**
  Repository      src/Context/*/Repository/**
  Reference       src/Context/*/Reference/**       # backed enums / reference data
  Security        src/Context/*/Security/**
  Shared          src/Context/*/Shared/**
  Infrastructure  src/Context/*/Infrastructure/**  # context-level adapters
  SharedKernel    src/SharedKernel/**
```

This matches the directory map in a Pragmatic FrankenPHP project's own `AGENTS.md`. `root_key: PFRANKEN_ROOT` is an optional env escape hatch for pinning the root; `--root` and `sofia`'s session root always win.

## Scope

This is the **declarative half** — root resolution, layer classification, and layer-aware `layers`/`grep`/`refs`, with zero code. The deeper structural commands (`schema` from Doctrine attributes, `routes` from Symfony `#[Route]`, `slice`, `messages`, `glossary`) need a PHP parser and ship as a separate executable plugin; this adapter is everything you get for free from the conventions alone.

## Authoring your own

This repo is a worked example of the sofia adapter format. To adapt `sf` to a different stack, copy `plugin.yaml`, change `root_markers`/`ext`/`layers` to your project's conventions, and `sf plugin install` it. See the [sofia adapter docs](https://github.com/sofia-ctx/sofia/blob/main/docs/adapters.md).
