# Development and release checks

The plugin exposes structural commands through a standalone Go binary and
declarative layers through `plugin.yaml`. Test parser changes with the Go suite
and verify the affected command against a representative Pragmatic FrankenPHP
project.

Before a release, run `make verify` and check that GoReleaser's archive names
match the `release.asset` template in `plugin.yaml`. The plugin installer expects
raw platform binaries and `checksums.txt` from the same release.

The release workflow attests the checksum manifest to the repository and tag.
Consumers can verify the detached bundle with GitHub CLI and then check the
binary digest against the authenticated manifest:

```sh
gh attestation verify checksums.txt --bundle checksums.txt.sigstore.json \
  --repo sofia-ctx/pfranken --source-ref refs/tags/vX.Y.Z
```

Replace `vX.Y.Z` with the expected release tag. The checksum manifest identifies
the artifact for each supported platform.
