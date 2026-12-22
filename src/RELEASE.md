# Release and artifact verification

Aqua 0.6.2 is packaged as a native Debian package. The project is licensed under the MIT License; see `LICENSE`.

## Build the Debian package

Run the build from this directory on a Debian-family system with Go and `dpkg-deb` installed:

```sh
go test ./...
go test -race ./...
go vet ./...
./package-deb.sh
```

The packaging script builds the Aqua binary, stages the runtime files and Debian metadata, and creates a package for the host's dpkg architecture:

```text
aqua-pm_0.6.2_<architecture>.deb
```

The script runs unit tests and `go vet` before building. The CI workflow additionally runs race tests and uploads the amd64 package as a workflow artifact.

## Verify a package checksum

When a release publishes a checksum manifest alongside the package, verify it after downloading both files:

```sh
sha256sum --check SHA256SUMS
```

A checksum detects changes only when the manifest itself comes from a trusted source. For authenticity, a future release may publish a detached signature for the manifest and make the corresponding public-key fingerprint available through an independent trusted channel.

## Release signing

Do not treat an artifact as signed unless a detached signature has actually been generated and verified with the intended publisher key. The current `package-deb.sh` builds the Debian package; it does not create a source ZIP, checksum manifest, or OpenPGP signature. Never commit or upload a private key.
