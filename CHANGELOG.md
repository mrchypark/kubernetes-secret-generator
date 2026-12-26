# Changelog

## 3.6.1

- Upgrade Go toolchain and builder image to Go 1.27.5 to resolve Go standard library CVEs flagged during container vulnerability scanning.

## 3.6.0

- Support RFC 4648 unpadded canonical encodings (`base64rawurl`, `base64raw`, `base32raw`) and reject unknown encoding values.
- Validate secret length (`> 0`), BasicAuth bcrypt 72-byte password limit, `StringSecret` empty/duplicate `fieldName`, and startup flags (`--secret-length`, `--ssh-key-length`, `--secret-encoding`).
- Add OpenAPI `enum` validation for `encoding` on `StringSecret` and `BasicAuth` CRDs.
- Support both `regenerate=true` and `regenerate=yes` for annotation-based string secret regeneration.
- Expose `secretEncoding` / `SECRET_ENCODING` in the Helm chart and deployment manifests, and harden `deploy/operator.yaml` and default RBAC manifests.
- Upgrade Go dependencies (`controller-runtime` v0.25.3, Kubernetes `v0.37.0`, `golang.org/x/crypto` v0.62.0) and remove deprecated `use-metrics-service` / `useMetricsService`, `github.com/pkg/errors`, `dario.cat/mergo`, `tools.go`, and unused legacy scripts.

## 3.5.0

- Add default-off `spec.rotationInterval` to `StringSecret`, `BasicAuth`, and `SSHKeyPair`.
- Accept an optional canonical base64 Ed25519 seed as an alternative supplied `SSHKeyPair` key source.
- Recreate deleted owned Secrets and additively repair missing or empty managed literal/generated keys.
- Preserve nonempty changed values, literal data, unrelated keys, type, labels, and ownership.
- Add multi-architecture signed images, SPDX SBOMs, vulnerability scanning, pinned container bases, and restricted Helm security defaults.
- Preserve the 3.4 Helm values, cluster-wide default scope, RBAC, leader election, CRD version, and normal in-place upgrade path.
