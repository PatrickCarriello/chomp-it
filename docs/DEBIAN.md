# Getting into Debian (and Ubuntu)

`debian/` builds the package the way Debian does: with dh-golang, offline,
against the Go libraries packaged in Debian unstable. CI builds it in a
`debian:sid` container on every pull request, runs every test, checks it with
lintian, installs it and runs it. The game goes to `/usr/games/chomp-it`, with
its man page, desktop entry and icon.

Once the package is in Debian unstable, it moves to `testing`, and Ubuntu
imports it into `universe` for its next release. Released Ubuntu versions,
LTS included, never receive it.

## Steps that need the maintainer

1. **A real e-mail address.** The maintainer address in `debian/control`,
   `debian/changelog` and `debian/copyright` is the GitHub noreply address,
   which cannot receive mail. Debian sends bug reports and its review there,
   so replace it before filing anything.
2. **File an ITP** (Intent To Package) bug against the `wnpp` pseudo-package,
   with `reportbug wnpp` (choose "ITP") or by mail to `submit@bugs.debian.org`.
   It gives a bug number, `#NNNNNNN`.
3. **Close the ITP** in `debian/changelog`:
   `* Initial release. (Closes: #NNNNNNN)`. Then remove
   `--suppress-tags initial-upload-closes-no-bugs` from the `debian` job in
   `.github/workflows/ci.yml`.
4. **Build and sign a source package** from the release tarball. Debian needs
   an OpenPGP key for that:

   ```sh
   git archive --prefix=chomp-it-1.0.1/ -o ../chomp-it_1.0.1.orig.tar.gz v1.0.1
   dpkg-buildpackage -S -sa      # signs with your key
   ```

5. **Upload to [mentors.debian.net](https://mentors.debian.net)** with `dput`,
   then file an RFS (Request For Sponsorship) bug against the
   `sponsorship-requests` pseudo-package. The Debian Go Packaging Team and the
   Debian Games Team are the natural sponsors; their mailing lists welcome
   RFS mails.
6. **After the sponsor uploads it**, the package waits in the NEW queue (days
   to weeks), then lands in unstable.

The sponsor may ask for changes, and may move `debian/` to a repository on
[salsa.debian.org](https://salsa.debian.org), as the teams usually do.

## A PPA

A Launchpad PPA builds from the same kind of signed source package
(`dput ppa:<user>/chomp-it`), but against the libraries of each Ubuntu
version. Older Ubuntu versions have an older tcell than the game needs, so a
PPA would only build for the newest ones.
