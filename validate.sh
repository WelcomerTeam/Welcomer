#!/usr/bin/env bash
set -euo pipefail

go build -o tools/requiredcheck tools/requiredcheck.go

# run tests first so their output is available even if a later vet check fails
dirs=(
    welcomer-core
    welcomer-backend
    welcomer-gateway
    welcomer-images
    welcomer-images-next
    welcomer-interactions
    sandwich
)

for d in "${dirs[@]}"; do
    if find "$d" -name '*_test.go' -print -quit | grep -q .; then
        echo "Running tests in $d..."
        if [[ "$d" == "welcomer-gateway" || "$d" == "welcomer-interactions" ]]; then
            (cd "$d" && ENVIRONMENT=development go test -v -count=1 ./...)
        else
            (cd "$d" && go test -v -count=1 ./...)
        fi
    else
        echo "Skipping $d (no _test.go files)"
    fi
done

# run vet
go vet ./sandwich/... &&
go vet ./welcomer-backend/... &&
go vet ./welcomer-gateway/... &&
go vet ./welcomer-images-next/... &&
go vet ./welcomer-images/... &&
go vet ./welcomer-interactions/... &&

go vet -vettool=./tools/requiredcheck ./sandwich/... &&
go vet -vettool=./tools/requiredcheck ./welcomer-backend/... &&
go vet -vettool=./tools/requiredcheck ./welcomer-gateway/... &&
go vet -vettool=./tools/requiredcheck ./welcomer-images-next/... &&
go vet -vettool=./tools/requiredcheck ./welcomer-images/... &&
go vet -vettool=./tools/requiredcheck ./welcomer-interactions/...