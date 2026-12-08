# Getting into Debian (and Ubuntu)

`debian/` builds the package the way Debian does: with dh-golang, offline,
against the Go libraries packaged in Debian unstable. CI builds it in a
`debian:sid` container on every pull request, runs every test, checks it with
lintian, installs it and runs it. The game goes to `/usr/games/chomp-it`, with
its man page, desktop entry and icon.

**Status: postponed.** The first ITP,
[#1156774](https://bugs.debian.org/1156774), was closed by a Debian developer
on the day it was filed: being a new game is not a reason to package it.
Debian rarely takes small new programs with no users, packaged by their own
author. The plan is to try again once the game has users, or someone in Debian
who wants it, after first asking on the Debian Games Team list
(`debian-devel-games@lists.debian.org`). A new ITP, or this one reopened, must
then say who uses the game and why Debian needs it. `debian/` stays, and CI
keeps building it.

Once the package is in Debian unstable, it moves to `testing`, and Ubuntu
imports it into `universe` for its next release. Released Ubuntu versions,
LTS included, never receive it.

## Steps that need the maintainer

1. **File an ITP** (Intent To Package) bug against the `wnpp` pseudo-package,
   by plain-text mail to `submit@bugs.debian.org` (or with `reportbug wnpp`).
   The reply gives a bug number, `#NNNNNNN`.
2. **Close the ITP** in `debian/changelog`:
   `* Initial release. (Closes: #NNNNNNN)`, and remove
   `--suppress-tags initial-upload-closes-no-bugs` from the `debian` job in
   `.github/workflows/ci.yml`.
3. **Tag the release** that `debian/changelog` names (`v1.0.2` for
   `1.0.2-1`). The Debian source package is that tag plus `debian/`; a source
   tree with changes outside `debian/` would not build.
4. **Make an OpenPGP key**, add it to the mentors.debian.net account and sign
   the source package with it:

   ```sh
   git checkout v1.0.2
   git archive --prefix=chomp-it-1.0.2/ -o ../chomp-it_1.0.2.orig.tar.gz v1.0.2
   dpkg-buildpackage -S -sa -d   # -d: the build dependencies are checked in CI
   ```

5. **Upload to [mentors.debian.net](https://mentors.debian.net)** with
   `dput mentors ../chomp-it_1.0.2-1_source.changes`, then file an RFS
   (Request For Sponsorship) bug against the `sponsorship-requests`
   pseudo-package. The Debian Go Packaging Team and the Debian Games Team are
   the natural sponsors.
6. **After the sponsor uploads it**, the package waits in the NEW queue (days
   to weeks), then lands in unstable.

The sponsor may ask for changes, and may move `debian/` to a repository on
[salsa.debian.org](https://salsa.debian.org), as the teams usually do.

## A PPA

A Launchpad PPA builds from the same kind of signed source package
(`dput ppa:<user>/chomp-it`), but against the libraries of each Ubuntu
version. Older Ubuntu versions have an older tcell than the game needs, so a
PPA would only build for the newest ones.
