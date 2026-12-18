# Release and artifact verification

Aqua is distributed under the MIT License. The complete license text is in `LICENSE` and is installed as package copyright documentation.

## Build

```sh
./package-deb.sh
# Place aqua-pm-0.6.1-source.zip beside the Debian package before signing.
GPG_KEY_ID="YOUR_KEY_FINGERPRINT" ./sign-release.sh
```

## Sign release artifacts with OpenPGP

A release signature must be created with the publisher's own private key. Never commit or upload a private key.

```sh
export GPG_KEY_ID="YOUR_PUBLIC_KEY_FINGERPRINT_OR_KEY_ID"
./sign-release.sh
```

This creates `SHA256SUMS.asc`. Publish the package, source ZIP, `SHA256SUMS`, and `SHA256SUMS.asc` together. Publish the corresponding public key or its fingerprint through a separate trusted channel (for example, the project's website or a verified maintainer profile).

Users can verify the signature and checksums with:

```sh
gpg --verify SHA256SUMS.asc SHA256SUMS
sha256sum --check SHA256SUMS
```

A valid checksum only detects accidental or malicious changes when the checksum itself is trusted. The detached OpenPGP signature authenticates the checksum manifest against the publisher's public key.

## GitHub release

Attach the `.deb`, source ZIP, `SHA256SUMS`, and `SHA256SUMS.asc` to the GitHub Release. Do not mark the release as signed until the signature has been generated and verified with the intended publisher key.
