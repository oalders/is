#!/usr/bin/env bats

bats_require_minimum_version 1.5.0

setup() {
    script="$BATS_TEST_DIRNAME/../bin/check-dev-image-go-version"
    cd "$BATS_TEST_TMPDIR"
    printf '    image: golang:1.26.12-alpine@sha256:abc\n' > docker-compose.yml
}

@test "matching versions pass" {
    printf 'go 1.24\ntoolchain go1.26.12\n' > go.mod
    run "$script"
    [ "${status}" -eq 0 ]
}

@test "mismatched versions fail" {
    printf 'go 1.24\ntoolchain go1.26.11\n' > go.mod
    run "$script"
    [ "${status}" -eq 1 ]
}

@test "missing toolchain fails" {
    printf 'go 1.24\n' > go.mod
    run "$script"
    [ "${status}" -eq 1 ]
}
