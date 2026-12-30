# Aqua release channels

Aqua exposes three package release channels: stable, testing, and unstable. Each channel maps to the matching APT suite in the configured package sources.

## Client behavior

aqua install PACKAGE discovers indexed versions through apt-cache madison, identifies the suite from the repository location, and displays the available releases. It recommends the newest version in stable. If no stable version is indexed, it falls back to APT's Candidate version and then the newest indexed version.

aqua install PACKAGE --channel CHANNEL chooses the newest indexed version from the named channel. aqua install PACKAGE --version VERSION selects an exact version. aqua versions PACKAGE lists available versions without installing anything.

Aqua passes the exact PACKAGE=VERSION selector to apt-get. When all packages in one install operation use the same channel, Aqua also supplies that suite as APT's target release. APT remains responsible for dependency resolution and the package transaction.

## Repository publishing contract

The future Aqua archive must publish signed APT metadata for all three suites:

- stable
- testing
- unstable

To preserve historical versions, each suite's Packages index must list every version retained for that channel, and the corresponding .deb files must remain available in the repository pool. Moving a tested release from Testing to Stable should preserve the package bytes and SHA-256 digest.

The repository must use APT's normal signed Release metadata and a dedicated repository signing key. Clients must verify the repository metadata through APT's trust configuration; HTTPS alone is not a substitute for signed package indexes.

Aqua's client does not currently create or enable repository sources. Do not add placeholder endpoints or an unverified signing key. The official repository hostnames, signing-key fingerprint, retention policy, and publishing pipeline must be established before the Aqua repositories can be enabled.

## Scope of the current implementation

The current client can discover and select versions present in configured APT indexes. It cannot retrieve an upstream release that is absent from those indexes. The complete Aqua-hosted historical archive and repository publishing service remain separate implementation work.
