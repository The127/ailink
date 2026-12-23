#!/usr/bin/env bash
# The part of deploy-release.sh that runs on the server. It starts the image of
# compose.next.yml, which its argument names, and checks that ailink answers.
#
# compose.previous.yml and the tag ailink:previous keep what ran before.
# deploy.unfinished exists from the start of a deployment until ailink answers.
set -euo pipefail

keep_what_runs() {
    local image_before
    image_before=$(sed -n 's/^ *image: *//p' compose.yml)

    if [ "$image_before" = "$1" ]; then return; fi
    # A version that never answered is nothing to go back to.
    if [ -f deploy.unfinished ] && [ -f compose.previous.yml ]; then return; fi

    cp compose.yml compose.previous.yml
    # Docker's cleanup removes an image without a tag once nothing runs it.
    if docker image inspect "$image_before" >/dev/null 2>&1; then
        docker tag "$image_before" ailink:previous
    fi
}

# The image has no shell or curl, and the server may have no curl either, so
# bash asks for the start page itself, at the container's own address.
answers() {
    local address status
    address=$(docker inspect -f '{{range .NetworkSettings.Networks}}{{println .IPAddress}}{{end}}' ailink | grep -m 1 .) || return 1
    status=$(
        exec 2>/dev/null 3<>"/dev/tcp/$address/8765" || exit 1
        printf 'GET / HTTP/1.0\r\n\r\n' >&3
        IFS= read -r -t 5 line <&3 && echo "$line"
    ) || return 1
    [[ $status == HTTP/1.?\ 200* ]]
}

answers_soon() {
    for _ in $(seq 30); do
        if answers; then return; fi
        sleep 1
    done
    return 1
}

say_how_to_go_back() {
    if [ ! -f compose.previous.yml ]; then
        echo "There is no version before this one to go back to."
        return
    fi
    cat <<'STEPS'
To go back to the version before, run this on the server:

  cd /opt/ailink
  docker compose stop
  mv compose.previous.yml compose.yml
  docker compose up -d

If the update changed the database, the older version can't read it. Then
restore your backup before the last step:
https://the127.github.io/ailink/run/#restore-a-backup

STEPS
}

main() {
    local image=$1
    cd /opt/ailink

    if ! docker pull "$image"; then
        echo "The server could not pull the image, so what ran before still runs." >&2
        exit 1
    fi

    if [ -f compose.yml ]; then keep_what_runs "$image"; fi
    touch deploy.unfinished
    mv compose.next.yml compose.yml

    if ! docker compose up -d || ! answers_soon; then
        docker logs --tail 20 ailink >&2 || true
        echo "ailink does not answer." >&2
        say_how_to_go_back >&2
        exit 1
    fi

    rm deploy.unfinished
    docker image prune -f --filter label=org.opencontainers.image.title=ailink >/dev/null || true
    say_how_to_go_back
}

# bash reads this script from its input, so nothing in it may read that too.
main "$@" </dev/null
