#!/bin/bash
# Finds the KMS key's keygrip, writes it to /tmp/keygrip, then execs the caller
# with the scdaemon chain live so that its gpg operations reach KMS.
#
#   GOOGLE_APPLICATION_CREDENTIALS  path to a mounted credentials file
#   KMS_PKCS11_CONFIG               path to a mounted libkmsp11 config.yaml with
#                                   generate_certs: true, because gnupg-pkcs11-scd
#                                   enumerates certificates, not bare keys

set -euo pipefail

if [ ! -f "${KMS_PKCS11_CONFIG:-}" ]; then
  echo "KMS_PKCS11_CONFIG must point to a mounted libkmsp11 config.yaml" >&2
  exit 1
fi
if [ ! -f "${GOOGLE_APPLICATION_CREDENTIALS:-}" ]; then
  echo "GOOGLE_APPLICATION_CREDENTIALS must point to a mounted credentials file" >&2
  exit 1
fi

# gpg-agent swallows gnupg-pkcs11-scd's stderr, so load libkmsp11 directly first:
# otherwise an auth failure shows up only as "No SmartCard daemon".
preflight=$(timeout 30s gnupg-pkcs11-scd --server </dev/null 2>&1 || true)
if grep -q "Could not load any provider" <<<"$preflight"; then
  echo "libkmsp11 failed to initialize, which is an auth or KMS access failure:" >&2
  echo "$preflight" >&2
  exit 1
fi

# Auto-spawn can return before gpg-agent.conf is read, which ignores
# scdaemon-program, so start the agent explicitly.
gpgconf --kill gpg-agent 2>/dev/null || true
gpg-agent --daemon --quiet

for _ in 1 2 3 4 5 6 7 8 9 10; do
  if gpg-connect-agent /bye >/dev/null 2>&1; then
    break
  fi
  sleep 1
done

# SCD LEARN prints: S KEY-FRIEDNLY <keygrip> /CN=<key-name>
# ("FRIEDNLY" is an upstream typo in gnupg-pkcs11-scd.)
learn=$(gpg-connect-agent "SCD LEARN" /bye 2>&1)

keygrip=$(echo "$learn" | awk '/KEY-FRIEDNLY/ {print $3; exit}')
if [ -z "$keygrip" ]; then
  echo "$learn" >&2
  echo "No KEY-FRIEDNLY line: check generate_certs in KMS_PKCS11_CONFIG, the key ring path, and the caller's KMS IAM (viewer on the ring, signerVerifier on the key)" >&2
  exit 1
fi
echo "$keygrip" > /tmp/keygrip

exec "$@"
