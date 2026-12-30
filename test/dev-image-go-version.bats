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
    [[ "${output}" == *"(go1.26.11)"*"(1.26.12)"* ]]
}

@test "go directive is used when there is no toolchain line" {
    printf 'go 1.26.12\n' > go.mod
    run "$script"
    [ "${status}" -eq 0 ]
}

@test "go directive that differs from the image fails" {
    printf 'go 1.24\n' > go.mod
    run "$script"
    [ "${status}" -eq 1 ]
    [[ "${output}" == *"(go1.24)"*"(1.26.12)"* ]]
}

@test "unversioned image fails" {
    printf 'go 1.24\ntoolchain go1.26.12\n' > go.mod
    printf '    image: golang:alpine\n' > docker-compose.yml
    run "$script"
    [ "${status}" -eq 1 ]
}

@test "no go version and unversioned image fail" {
    printf 'module example.com/x\n' > go.mod
    printf '    image: golang:alpine\n' > docker-compose.yml
    run "$script"
    [ "${status}" -eq 1 ]
}

@test "text after the toolchain version is ignored" {
    printf 'go 1.24\ntoolchain go1.26.12 // pinned\n' > go.mod
    run "$script"
    [ "${status}" -eq 0 ]
}

@test "pre-release suffix is compared" {
    printf 'go 1.24\ntoolchain go1.27rc1\n' > go.mod
    printf '    image: golang:1.27-alpine\n' > docker-compose.yml
    run "$script"
    [ "${status}" -eq 1 ]
    [[ "${output}" == *"(go1.27rc1)"*"(1.27)"* ]]
}

@test "matching pre-release versions pass" {
    printf 'go 1.24\ntoolchain go1.27rc1\n' > go.mod
    printf '    image: golang:1.27rc1-alpine\n' > docker-compose.yml
    run "$script"
    [ "${status}" -eq 0 ]
}

@test "pre-release go directive is compared" {
    printf 'go 1.27rc1\n' > go.mod
    printf '    image: golang:1.27-alpine\n' > docker-compose.yml
    run "$script"
    [ "${status}" -eq 1 ]
    [[ "${output}" == *"(go1.27rc1)"*"(1.27)"* ]]
}
