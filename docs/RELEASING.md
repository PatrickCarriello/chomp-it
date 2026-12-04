# Releasing

A release is published by pushing a version tag from an up-to-date `main`:

```sh
git checkout main && git pull
git tag v1.0.0
git push origin v1.0.0
```

The [Release workflow](../.github/workflows/release.yml) runs the tests and
then [GoReleaser](https://goreleaser.com) with [.goreleaser.yaml](../.goreleaser.yaml).

## What a release publishes

| Where | What | Needs |
|---|---|---|
| GitHub release | `.tar.gz`, `.zip`, `.deb`, AppImages, `checksums.txt` | nothing |
| GitHub release | `checksums.txt.sigstore.json`, the signature of `checksums.txt` | nothing |
| [Homebrew](https://brew.sh) tap | a cask in `PatrickCarriello/homebrew-tap` | `PACKAGES_TOKEN` |
| [Scoop](https://scoop.sh) bucket | a manifest in `PatrickCarriello/scoop-bucket` | `PACKAGES_TOKEN` |
| [winget](https://learn.microsoft.com/windows/package-manager/) | a pull request to `microsoft/winget-pkgs` | `PACKAGES_TOKEN` |

Without the `PACKAGES_TOKEN` secret, the last three are skipped and the
release still succeeds. CI builds all of it on every pull request, without
publishing or signing.

## One-time setup for Homebrew, Scoop and winget

1. Create two empty public repositories, each with a README so that it has a
   `main` branch: `homebrew-tap` and `scoop-bucket`.
2. Fork [microsoft/winget-pkgs](https://github.com/microsoft/winget-pkgs) into
   your account, keeping the name `winget-pkgs`.
3. Create a classic personal access token with the `public_repo` scope at
   <https://github.com/settings/tokens>. A fine-grained token cannot open the
   pull request to `microsoft/winget-pkgs`.
4. Add it as an Actions secret named `PACKAGES_TOKEN` to the **chomp-it**
   repository, where the release workflow runs (Settings → Secrets and
   variables → Actions), not to the three repositories above.

The next release then also publishes to those channels. Players install with:

```sh
brew install PatrickCarriello/tap/chomp-it                               # macOS, Linux
scoop bucket add chomp-it https://github.com/PatrickCarriello/scoop-bucket  # Windows
scoop install chomp-it
winget install PatrickCarriello.ChompIt                                  # Windows
```

The winget pull request is reviewed by Microsoft's bots and moderators: the
package shows up in `winget` once it is merged, usually within days. Its first
submission may get questions in the pull request.

The binaries are not signed, so the Homebrew cask removes macOS's quarantine
flag when installing, and Windows may still show SmartScreen.

## Checking a download

`checksums.txt` lists the SHA-256 of every file, and its signature proves it
came from this repository's release workflow. With
[cosign](https://docs.sigstore.dev/cosign/system_config/installation/):

```sh
cosign verify-blob checksums.txt \
  --bundle checksums.txt.sigstore.json \
  --certificate-identity-regexp '^https://github.com/PatrickCarriello/chomp-it/' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
sha256sum --ignore-missing -c checksums.txt
```
