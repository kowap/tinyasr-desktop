#!/bin/bash
# Run once per Mac. Builds only use the existing identity, never rotate it.
set +x
set -euo pipefail
umask 077

name='TinyASR Desktop Local Signing'
config="$(dirname "$0")/../mygo.json"
if [[ $(/usr/bin/plutil -extract macos.signingIdentity raw -o - "$config") != "$name" ]]; then
    echo "The project is configured for a different signing identity." >&2
    exit 1
fi

has_identity() {
    # Local self-signed identities are listed without the trusted-only -v flag.
    /usr/bin/security find-identity -p codesigning | /usr/bin/grep -F "\"$name\"" >/dev/null
}

if has_identity; then
    echo "Reusing $name in Keychain."
    exit 0
fi
if /usr/bin/security find-certificate -c "$name" >/dev/null 2>&1; then
    echo "Found the certificate without a signing identity. Check its private key in Keychain Access." >&2
    exit 1
fi

tmp=$(/usr/bin/mktemp -d /private/tmp/tinyasr-cert.XXXXXXXX)
trap '/bin/rm -f "$tmp/signing.cnf" "$tmp/local.p12"; /bin/rmdir "$tmp"' EXIT
cat >"$tmp/signing.cnf" <<EOF
[req]
prompt=no
distinguished_name=subject
x509_extensions=signing
[subject]
CN=$name
[signing]
basicConstraints=critical,CA:FALSE
keyUsage=critical,digitalSignature
extendedKeyUsage=critical,codeSigning
subjectKeyIdentifier=hash
EOF

# Only the encrypted PKCS#12 touches disk. The one-use password travels
# through pipes, outside the command arguments and environment.
password=$(/usr/bin/openssl rand -hex 32)
/usr/bin/openssl req -newkey rsa:3072 -nodes -x509 -days 3650 -sha256 \
    -config "$tmp/signing.cnf" -keyout /dev/stdout -out /dev/stdout 2>/dev/null |
    /usr/bin/openssl pkcs12 -export -name "$name" -out "$tmp/local.p12" \
        -passout fd:3 3< <(printf '%s\n' "$password")

# Limit the trusted tool to codesign. Request a non-exportable key (-x),
# although macOS may ignore this flag for PKCS#12. Leave trust settings intact.
printf 'import %s/local.p12 -f pkcs12 -P %s -x -T /usr/bin/codesign\n' "$tmp" "$password" |
    /usr/bin/security -i >/dev/null 2>&1
unset password
if ! has_identity; then
    echo "Keychain import failed. Check that the login keychain is unlocked." >&2
    exit 1
fi
echo "Created $name in Keychain."
