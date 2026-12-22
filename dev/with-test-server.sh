#!/usr/bin/env bash
# Runs a command against an ailink of its own, with a test issuer and an empty
# database, and writes the server's coverage to a file.
#
#   dev/with-test-server.sh coverage/api.out command...
#
# The command finds the server in $AILINK_TEST_URL and the Hurl variables, like
# the tokens, in the file $AILINK_TEST_VARIABLES.
set -euo pipefail

coverage=$1
shift

work=$(mktemp -d)
pids=()
cleanup() {
    for pid in "${pids[@]}"; do kill "$pid" 2>/dev/null || true; done
    wait 2>/dev/null || true
    rm -rf "$work"
}
trap cleanup EXIT

# found prints the first match of a sed pattern in a file, as soon as there is one.
# The servers take free ports, so that two runs at once don't talk to each other.
found() {
    local value
    for _ in $(seq 100); do
        value=$(sed -n "$1" "$2" 2>/dev/null | head -n 1)
        if [ -n "$value" ]; then
            echo "$value"
            return
        fi
        sleep 0.1
    done
    echo "nothing matching $1 showed up in $2" >&2
    exit 1
}

go tool golinq build -cover -coverpkg=ailink/... -o "$work/ailink" .
go build -o "$work/testissuer" ./dev/testissuer
mkdir "$work/coverage"

"$work/testissuer" -variables "$work/variables" &
pids+=($!)
issuer=$(found 's/^issuer=//p' "$work/variables")

GOCOVERDIR="$work/coverage" \
    AILINK__LISTEN_ADDRESS=127.0.0.1:0 \
    AILINK__DATABASE__PATH="$work/ailink.db" \
    AILINK__OIDC__ISSUER="$issuer" \
    AILINK__UI__DIR="$work" \
    "$work/ailink" serve 2> >(tee "$work/server.log" >&2) &
server=$!
pids+=("$server")
url=$(found 's/.*ailink on \(http:[^ ]*\)$/\1/p' "$work/server.log")

AILINK_TEST_URL="$url" AILINK_TEST_VARIABLES="$work/variables" "$@"

# The server writes its coverage when it stops.
kill "$server"
wait "$server"
mkdir -p "$(dirname "$coverage")"
go tool covdata textfmt -i="$work/coverage" -o "$coverage"
