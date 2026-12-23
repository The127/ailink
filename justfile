# The linter runs through golinq's precompiler by itself. Everything that builds
# or runs Go goes through `go tool golinq`.
mod docs

golinq := "go tool golinq"
keyline_image := "ghcr.io/the127/keyline:dev-b5dd5f84340a2c3676ca17c187613f07e92419f3"

# List the recipes.
default:
    @{{just_executable()}} --list

# Install the packages of the browser app.
ui-install:
    cd ui && pnpm install --frozen-lockfile

# Generate the browser app's API client from the server's routes.
generate-client folder="src/api/generated": ui-install
    mkdir -p bin
    {{golinq}} run ./dev/openapi > bin/openapi.json
    cd ui && pnpm exec openapi-ts --no-log-file --output "{{folder}}"

# Build the browser app and the server.
build: ui-install
    cd ui && pnpm build
    {{golinq}} build -tags embedui -o ailink .

# Start a throwaway Keyline and its login page for local development.
dev-up:
    docker run -d --rm --name ailink-dev-keyline --platform linux/amd64 -p 8091:8081 -v "{{justfile_directory()}}/dev/keyline.yaml:/app/config.yaml:ro" {{keyline_image}} /app/api --config /app/config.yaml
    docker run -d --rm --name ailink-dev-keyline-ui --platform linux/amd64 -p 5180:80 -e KEYLINE_API_URL=http://localhost:8091 -e KEYLINE_HOST=http://localhost:5180 ghcr.io/the127/keyline-ui:v0.4.5
    @echo "Waiting for Keyline."
    curl -fsS -o /dev/null --retry 60 --retry-delay 1 --retry-all-errors http://localhost:8091/oidc/karo/.well-known/openid-configuration

# Stop them.
dev-down:
    docker stop ailink-dev-keyline ailink-dev-keyline-ui

# Run ailink against the local Keyline.
run: build
    AILINK__LISTEN_ADDRESS=localhost:8765 AILINK__OIDC__ISSUER=http://localhost:8091/oidc/karo ./ailink serve

# Build the programs of a release, and their checksums, into dist/.
release-build: ui-install
    #!/usr/bin/env sh
    set -eu
    rm -rf dist
    mkdir -p dist bin
    go build -o bin/golinq github.com/The127/golinq/cmd/golinq
    (cd ui && pnpm build)
    for os in linux darwin windows; do
        for arch in amd64 arm64; do
            extension=
            if [ "$os" = windows ]; then extension=.exe; fi
            CGO_ENABLED=0 GOOS=$os GOARCH=$arch bin/golinq build -tags embedui -trimpath -ldflags='-s -w' -o "dist/ailink_${os}_${arch}$extension" .
        done
    done
    cd dist && sha256sum ailink_* > SHA256SUMS

# Build the container image for an x86 server.
image:
    docker build --platform linux/amd64 --tag ailink:latest .

# Deploy a release, like `just deploy 0.4.0`, to $AILINK_DEPLOY_HOST.
deploy $version="":
    @dev/deploy-release.sh "$version"

# Try a change before it is merged: build your folder and run it on $AILINK_DEPLOY_HOST.
deploy-own-build: image
    #!/usr/bin/env sh
    set -eu
    host=${AILINK_DEPLOY_HOST:?set it to the SSH target, like user@server}
    docker save ailink:latest | gzip | ssh "$host" 'gunzip | docker load'
    scp deploy/compose.yml "$host:/opt/ailink/compose.yml"
    # What dev/deploy-release.sh kept from an earlier release would no longer be the version before.
    ssh "$host" 'cd /opt/ailink && rm -f compose.previous.yml deploy.unfinished && docker compose up -d && sleep 5 \
        && if [ "$(docker inspect -f "{{{{.State.Running}} {{{{.RestartCount}}" ailink)" != "true 0" ]; then docker logs --tail 20 ailink; exit 1; fi \
        && docker image prune -f --filter label=org.opencontainers.image.title=ailink >/dev/null'

# Run the Go unit tests with the race detector, and write coverage/unit.out.
test:
    mkdir -p coverage
    {{golinq}} test -race -coverpkg=ailink/... -coverprofile=coverage/unit.out ./...

# Run the unit and integration tests, and write coverage/integration.out.
test-integration:
    mkdir -p coverage
    {{golinq}} test -race -tags integration -coverpkg=ailink/... -coverprofile=coverage/integration.out ./...

# Run the API tests in api-tests/ against a server of their own, and write coverage/api.out.
test-api:
    dev/with-test-server.sh coverage/api.out sh -c 'hurl --test --variables-file "$AILINK_TEST_VARIABLES" --variable "url=$AILINK_TEST_URL" api-tests/*.hurl'

# Test the OpenCode plugin with in-memory MCP connections.
test-opencode:
    cd opencode && npm ci --ignore-scripts --no-audit --no-fund && npm test

# Run the tests of the browser app, and write ui/coverage/lcov.info.
test-ui: ui-install
    cd ui && pnpm test --coverage

# Run the end-to-end tests in Chrome. Needs `just dev-up`.
test-e2e: build
    cd ui && pnpm e2e

# Build and vet the Go code.
vet:
    {{golinq}} build ./...
    {{golinq}} vet -tags integration ./...

# Lint the Go code, the browser app and the GitHub workflows.
lint: ui-install
    golangci-lint run ./...
    actionlint
    cd ui && pnpm lint && pnpm exec vue-tsc --noEmit

# Format the Go code in place.
fmt:
    golangci-lint fmt ./...

# Check which packages may import which, as arch-go.yml says.
arch:
    go tool arch-go

# Check that the browser app's API client matches the server's routes.
check-client: (generate-client "../bin/generated-client")
    #!/usr/bin/env sh
    set -eu
    if ! diff -r ui/src/api/generated bin/generated-client; then
        echo "The API client in ui/src/api/generated doesn't match the server's routes. Run 'just generate-client' and commit the result." >&2
        exit 1
    fi

# Check the dependencies for known vulnerabilities.
vuln: ui-install
    govulncheck ./...
    cd ui && pnpm audit --prod

# Check every commit for secrets, like private keys.
secrets:
    gitleaks git --redact --no-banner --log-opts=HEAD

# Make an SBOM of what we ship, and check that every part of it has a license .grant.yaml allows.
licenses: ui-install
    #!/usr/bin/env sh
    set -eu
    rm -rf bin
    mkdir -p bin/ui
    {{golinq}} build -o bin/go/ailink .
    # Only what the browser app ships, not the tools that build it.
    cp ui/package.json ui/pnpm-lock.yaml bin/ui/
    (cd bin/ui && pnpm install --prod --frozen-lockfile --ignore-scripts --config.node-linker=hoisted >/dev/null)
    # syft would list the whole lockfile, build tools included, and it has no licenses.
    rm bin/ui/pnpm-lock.yaml bin/ui/package.json
    for part in go ui; do
        # For a folder syft only reads lockfiles unless asked to read installed packages.
        # Some packages ship their GitHub workflows, which we neither run nor ship.
        syft scan "dir:bin/$part" --config .syft.yaml --select-catalogers +javascript-package-cataloger,-github-actions-usage-cataloger -q -o "syft-json=bin/$part.sbom.json"
        if ! jq -e '.artifacts | length > 0' "bin/$part.sbom.json" >/dev/null; then
            echo "syft found nothing in bin/$part" >&2
            exit 1
        fi
        unreviewed=$(jq -r '.artifacts[] | .name as $module | .licenses[]? | select(.value | startswith("sha256:")) | "\($module) \(.value) \(.urls[0] // "")"' "bin/$part.sbom.json" \
            | awk 'NR == FNR { if (!/^#/ && NF) reviewed[$1 " " $2] = 1; next } !reviewed[$1 " " $2]' .licenses-reviewed - | sort -u)
        if [ -n "$unreviewed" ]; then
            echo "syft can't identify these license files. Read them and add them to .licenses-reviewed:" >&2
            echo "$unreviewed" >&2
            exit 1
        fi
        excepted=$(awk '!/^#/ && NF' .licenses-excepted | jq -R 'split(" ")' | jq -s .)
        jq --argjson excepted "$excepted" '.artifacts |= map(. as $a | .licenses |= map(select([$a.name, $a.version, .spdxExpression] as $found | $excepted | index([$found]) | not)))' \
            "bin/$part.sbom.json" > "bin/$part.checked.sbom.json"
        grant check --config .grant.yaml "bin/$part.checked.sbom.json"
    done

# Run every check CI runs, except the end-to-end tests.
ci: secrets vet lint arch check-client vuln test test-integration test-api test-ui test-opencode licenses docs::build
