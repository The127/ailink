# Releases

Each [release](https://github.com/The127/ailink/releases) has:

| What | Name |
|---|---|
| The program for Linux, macOS and Windows | `ailink_<system>_<arch>` |
| Checksums of the programs | `SHA256SUMS` |
| Their signature | `SHA256SUMS.sigstore.json` |
| The container image for x86 and ARM | `ghcr.io/the127/ailink:<version>` |

The programs and the image both contain the browser app, so either can run the
[server](run.md). Note that the programs of version 0.1.0 don't contain it.

## Check a release

The release workflow signs every release with
[cosign](https://docs.sigstore.dev/cosign/system_config/installation/), under its
own identity. To check that an image is from that workflow, run:

```sh
cosign verify ghcr.io/the127/ailink:latest \
  --certificate-identity https://github.com/The127/ailink/.github/workflows/release.yaml@refs/heads/main \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

For a program you downloaded, get `SHA256SUMS` and `SHA256SUMS.sigstore.json`
from the same release. First, check the signature of the checksums:

```sh
cosign verify-blob SHA256SUMS \
  --bundle SHA256SUMS.sigstore.json \
  --certificate-identity https://github.com/The127/ailink/.github/workflows/release.yaml@refs/heads/main \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

Then check the program against them:

```sh
sha256sum --ignore-missing -c SHA256SUMS
```
