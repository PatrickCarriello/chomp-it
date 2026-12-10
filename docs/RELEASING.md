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
| [AUR](https://aur.archlinux.org) | the `chomp-it-bin` package | `AUR_KEY` |
| [Snap Store](https://snapcraft.io) | the `chomp-it` snap, in the stable channel | `SNAPCRAFT_STORE_CREDENTIALS` |

A channel whose secret is missing is skipped, and the release still
succeeds. CI builds all of it on every pull request, without publishing or
signing, and installs the `.deb` and the snap to run them.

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
brew install PatrickCarriello/tap/chomp-it                               # macOS (Linux too)
scoop bucket add chomp-it https://github.com/PatrickCarriello/scoop-bucket  # Windows
scoop install chomp-it
winget install PatrickCarriello.ChompIt                                  # Windows
```

The winget pull request is reviewed by Microsoft's bots and moderators: the
package shows up in `winget` once it is merged, usually within days. Its first
submission may get questions in the pull request.

### Testing a winget manifest on Windows

The winget pull request's checklist asks whether the manifest was validated
and installed locally. The release workflow pushes the manifest to the
`chomp-it-X.Y.Z` branch of your `winget-pkgs` fork. To test it, open
PowerShell and set the version:

```powershell
$version = "1.0.2"
$dir = "$env:TEMP\chomp-it-manifest-$version"
New-Item -ItemType Directory -Force $dir | Out-Null
$base = "https://raw.githubusercontent.com/PatrickCarriello/winget-pkgs/chomp-it-$version/manifests/p/PatrickCarriello/ChompIt/$version"
foreach ($f in "PatrickCarriello.ChompIt.yaml", "PatrickCarriello.ChompIt.installer.yaml", "PatrickCarriello.ChompIt.locale.en-US.yaml") {
  Invoke-WebRequest "$base/$f" -OutFile "$dir\$f"
}

winget validate --manifest $dir   # expect "Manifest validation succeeded."
```

Installing from a local manifest must be allowed once, from PowerShell run as
administrator:

```powershell
winget settings --enable LocalManifestFiles
```

Then, back in the first PowerShell:

```powershell
winget install --manifest $dir
```

Open a new terminal, so that `chomp-it` is on the `PATH`, and check that
`chomp-it --version` prints the version and the game opens. To clean up:

```powershell
winget uninstall --manifest $dir   # or: winget uninstall PatrickCarriello.ChompIt
```

As administrator, `winget settings --disable LocalManifestFiles` turns local
manifests off again. If both checks pass, tick the two boxes in the pull
request's description: it is yours, so you can edit it.

The binaries are not signed, so the Homebrew cask removes macOS's quarantine
flag when installing, and Windows may still show SmartScreen.

## One-time setup for the AUR

1. Create an account at <https://aur.archlinux.org/register>.
2. Make an SSH key without a passphrase, only for this:
   `ssh-keygen -t ed25519 -N "" -C chomp-it-aur -f aur_key`.
3. Paste `aur_key.pub` into "SSH Public Key" in your AUR account settings.
4. Add the contents of `aur_key` (the private key) as the `AUR_KEY` Actions
   secret of the **chomp-it** repository, then delete both files.

The first release with the secret creates the package; there is nothing to
register before. Players install with an AUR helper, such as
`yay -S chomp-it-bin`.

## One-time setup for the Snap Store

1. Create an account at <https://snapcraft.io/account> and install snapcraft
   (`sudo snap install snapcraft --classic`).
2. Reserve the name: `snapcraft login`, then `snapcraft register chomp-it`.
3. Export credentials that can only upload this snap:

   ```sh
   snapcraft export-login --snaps=chomp-it \
     --acls package_access,package_push,package_update,package_release creds.txt
   ```

4. Add the contents of `creds.txt` as the `SNAPCRAFT_STORE_CREDENTIALS`
   Actions secret of the **chomp-it** repository, then delete the file. The
   credentials expire after a year by default; export new ones then.

The snap is strictly confined. It may read files in the player's home, for
`--play`. Players install with `sudo snap install chomp-it`. The first upload
of a new snap may wait for a manual review in the store.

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
