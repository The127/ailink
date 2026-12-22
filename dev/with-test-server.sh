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

wait_for() {
    for _ in $(seq 100); do
        curl -fsS -o /dev/null "$1" 2>/dev/null && return
        sleep 0.1
    done
    echo "$1 doesn't answer" >&2
    exit 1
}

go tool golinq build -cover -coverpkg=ailink/... -o "$work/ailink" .
go build -o "$work/testissuer" ./dev/testissuer
mkdir "$work/coverage"

"$work/testissuer" -addr 127.0.0.1:8799 -variables "$work/variables" &
pids+=($!)
wait_for http://127.0.0.1:8799/.well-known/openid-configuration

GOCOVERDIR="$work/coverage" \
    AILINK__LISTEN_ADDRESS=127.0.0.1:8798 \
    AILINK__DATABASE__PATH="$work/ailink.db" \
    AILINK__OIDC__ISSUER=http://127.0.0.1:8799 \
    AILINK__UI__DIR="$work" \
    "$work/ailink" serve &
server=$!
pids+=("$server")
wait_for http://127.0.0.1:8798/api/config

AILINK_TEST_URL=http://127.0.0.1:8798 AILINK_TEST_VARIABLES="$work/variables" "$@"

# The server writes its coverage when it stops.
kill "$server"
wait "$server"
mkdir -p "$(dirname "$coverage")"
go tool covdata textfmt -i="$work/coverage" -o "$coverage"
