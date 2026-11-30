# Gaia binary-only release

This tag contains **no Gaia source code**. It points to a standalone commit
that is not part of the Gaia commit history. The commit contains only this
README and Gaia's Apache-2.0 `LICENSE`. Every binary-only release uses this
same commit.

## Do not build from source

- The "Source code (zip)" and "Source code (tar.gz)" archives of this release
  contain only this README and `LICENSE`.
- No branch or tag in this repository builds this release. A `gaiad` binary
  built from `main`, a `release/*` branch, or any other tag is **not** this
  release and must not be used in its place.

## Use the prebuilt binary

Download the binaries attached to the release. Only the platforms listed
there are provided.

Verify the checksum and the signature before installing. Replace `<tag>`
with the release tag:

```bash
sha256sum -c SHA256SUMS-<tag>.txt
gpg --verify gaiad-<tag>-linux-amd64.asc gaiad-<tag>-linux-amd64
```

The signing keys are published in
[cosmos/security](https://github.com/cosmos/security/tree/main/release/gaia/signing).

The expected SHA-256 values are also in the signed tag message:

```bash
git fetch origin tag <tag>
git tag -v <tag>
```

After installing, `gaiad version` must print the release tag.
