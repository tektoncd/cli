# Verifying Tekton CLI Releases

Tekton CLI release artifacts are cryptographically signed using [Sigstore](https://www.sigstore.dev/) cosign for supply chain security.

> **Note:** signing is not live yet. Releases up to and including `v0.47.1` are
> unsigned, and the signing identity below is still to be determined — see
> [#3297](https://github.com/tektoncd/cli/issues/3297). This document describes
> how verification will work once the release pipeline has a Fulcio-trusted
> signing identity.

## Prerequisites

Install cosign to verify the signatures:

```bash
# macOS
brew install cosign

# Linux
wget https://github.com/sigstore/cosign/releases/latest/download/cosign-linux-amd64
chmod +x cosign-linux-amd64
sudo mv cosign-linux-amd64 /usr/local/bin/cosign

# Windows
choco install cosign
```

## Verifying Release Artifacts

Each signed release includes:
- `checksums.txt` - SHA256 checksums of all release artifacts
- `checksums.txt.bundle` - Sigstore bundle holding the signature, the signing
  certificate and the transparency log entry for `checksums.txt`

### Step 1: Download Release Files

Download the release artifacts from the [GitHub Releases page](https://github.com/tektoncd/cli/releases):

```bash
VERSION=v0.x.x  # Replace with a release that ships checksums.txt.bundle
wget https://github.com/tektoncd/cli/releases/download/${VERSION}/checksums.txt
wget https://github.com/tektoncd/cli/releases/download/${VERSION}/checksums.txt.bundle
```

### Step 2: Verify the Signature

Use cosign to verify that the checksums file was signed by the official Tekton CLI release pipeline:

```bash
cosign verify-blob \
  --bundle checksums.txt.bundle \
  --certificate-identity="<RELEASE_SIGNER_IDENTITY>" \
  --certificate-oidc-issuer="<RELEASE_OIDC_ISSUER>" \
  checksums.txt
```

Pass the signer's exact certificate identity rather than a prefix pattern. A
prefix such as `^https://github.com/tektoncd/cli` also matches unrelated
repositories like `tektoncd/cli-other`, so an unintended signer would pass the
check. If you must use `--certificate-identity-regexp`, anchor it at both ends
and escape the separators.

A successful verification will output:
```
Verified OK
```

### Step 3: Verify Artifact Checksums

After verifying the signature, check that your downloaded artifact matches the checksums:

```bash
# Download the artifact you want. Archive names drop the tag's leading "v".
wget https://github.com/tektoncd/cli/releases/download/${VERSION}/tkn_${VERSION#v}_Linux_x86_64.tar.gz

# Verify checksum (Linux/macOS)
sha256sum --check --ignore-missing checksums.txt

# On macOS, you can also use:
shasum -a 256 -c checksums.txt --ignore-missing
```

## What This Verifies

The signature verification proves:

1. **Authenticity**: The artifacts were produced by the official Tekton CLI release pipeline running in the tektoncd/cli repository
2. **Integrity**: The artifacts have not been tampered with since they were signed
3. **Non-repudiation**: The signature is recorded in the public Sigstore transparency log (Rekor)

## Keyless Signing

Tekton CLI uses **keyless signing** with Sigstore, which means:
- No long-lived signing keys to manage or compromise
- Identity is bound to the OIDC token of the workload running the release
  pipeline
- All signatures are logged in the public Rekor transparency log
- Verification uses the ephemeral certificate carried in the release bundle

## Troubleshooting

### Certificate Identity Mismatch

If verification fails with a certificate identity error, check that the
`--certificate-identity` and `--certificate-oidc-issuer` values you passed
match the ones published for that release. Do not work around the error by
loosening the identity to a wildcard or a bare prefix: that makes the command
accept any signer and the check stops proving anything about authenticity.

### Network Issues

Cosign requires network access to:
- Rekor transparency log (rekor.sigstore.dev)
- Fulcio certificate authority (fulcio.sigstore.dev)
- TUF root (tuf-repo-cdn.sigstore.dev)

Ensure your network allows outbound HTTPS connections to these services.

### Offline Verification

For offline environments, you can use the `--offline` flag with cosign, but you'll need to fetch the Rekor entry and Fulcio certificate chain beforehand.

## More Information

- [Sigstore Documentation](https://docs.sigstore.dev/)
- [Cosign Documentation](https://docs.sigstore.dev/cosign/overview/)
- [SLSA Framework](https://slsa.dev/)
