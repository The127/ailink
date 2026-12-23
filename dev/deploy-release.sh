#!/usr/bin/env bash
# Deploys a release to /opt/ailink on $AILINK_DEPLOY_HOST, if the release
# workflow signed its image.
#
#   dev/deploy-release.sh 0.4.0
set -euo pipefail
export LC_ALL=C

fail() {
    echo "$1" >&2
    exit 1
}

# The version ends up in a URL and in a shell on the server.
version=${1:-}
version=${version#v}
[ -n "$version" ] || fail "Name the version to deploy, like 'just deploy 0.4.0'. The releases are on https://github.com/The127/ailink/releases."
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || fail "That is not a version. Write it like 0.4.0."

host=${AILINK_DEPLOY_HOST:?set it to the SSH target, like user@server}
for tool in curl jq cosign ssh; do
    command -v "$tool" >/dev/null || fail "$tool is missing. The Nix shell has it, or install it yourself."
done

folder=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
repository=ghcr.io/the127/ailink

# A tag can be moved to another image. The version is looked up only here, and
# everything after this uses the digest, which always names the same image.
token=$(curl -fsS "https://ghcr.io/token?scope=repository:the127/ailink:pull" | jq -er .token)
answer=$(curl -sS --head -o /dev/null -w '%{http_code} %header{docker-content-digest}' \
    -H "Authorization: Bearer $token" \
    -H "Accept: application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json" \
    "https://ghcr.io/v2/the127/ailink/manifests/v$version")
status=${answer%% *}
digest=${answer#* }
[ "$status" != 404 ] || fail "There is no image for version $version. A new release needs a few minutes until its image is there. The releases are on https://github.com/The127/ailink/releases."
[ "$status" = 200 ] || fail "The registry answered $status when asked for version $version, so nothing was deployed."
[[ $digest =~ ^sha256:[0-9a-f]{64}$ ]] || fail "The registry named no digest for version $version, so nothing was deployed."
image="$repository@$digest"

echo "Checking the signature of $image."
cosign verify "$image" \
    --certificate-identity https://github.com/The127/ailink/.github/workflows/release.yaml@refs/heads/main \
    --certificate-oidc-issuer https://token.actions.githubusercontent.com >/dev/null \
    || fail "The signature of version $version could not be verified, so nothing was deployed."

compose=$(<"$folder/../deploy/compose.yml")
compose=${compose/image: ailink:latest/image: $image}
[[ $compose == *"image: $image"* ]] || fail "deploy/compose.yml has no line 'image: ailink:latest' to put the release into."

cat <<NOTICE

An update can change the database, and an older version can't read it then.
Back it up first: https://the127.github.io/ailink/run/#back-up-the-data

NOTICE
printf 'Deploy version %s now? [y/N] ' "$version"
read -r confirmation || confirmation=
[[ $confirmation == [yY] ]] || fail "Nothing was deployed."

ssh "$host" 'cat > /opt/ailink/compose.next.yml' <<<"$compose"
# shellcheck disable=SC2029 # The image was checked above to hold only the name and a digest.
ssh "$host" "bash -s -- '$image'" <"$folder/deploy-release-on-server.sh"
echo "Version $version is running."
