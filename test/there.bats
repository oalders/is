#!/usr/bin/env bats

bats_require_minimum_version 1.5.0

tmux=./testdata/bin/tmux

@test "is there tmux" {
    ./is there $tmux
    run ! ./is there tmuxxx
}

@test "non-zero when cli does not exist" {
    ./is there $tmux
    run ! ./is there tmuxxx
}

@test "is there bash" {
    run ./is there bash --verbose
    echo $status
    [ "$status" -eq 0 ]
}

@test "is there bash --verbose" {
    run ./is there bash --verbose
    echo $status
    [ "$status" -eq 0 ]
}

@test "is there bash --json" {
    run ./is there bash --json
    echo $status
    [ "$status" -eq 0 ]
}

@test "is there bash --all" {
    run ./is there bash --all
    echo $status
    [ "$status" -eq 0 ]
}

@test "is there bash --json --all" {
    run ./is there bash --json --all
    echo $status
    [ "$status" -eq 0 ]
}

@test "shell metacharacters in name do not inject" {
    run ./is there "bash; echo INJECTED"
    [ "$status" -eq 1 ]
    [[ "$output" != *"INJECTED"* ]]
}

@test "is there shell builtin" {
    run ./is there cd
    [ "$status" -eq 0 ]
}

@test "relative PATH entry does not run a binary from the current directory" {
    is="$PWD/is"
    [ -x "$is" ]
    cd "$BATS_TEST_TMPDIR"
    marker="$BATS_TEST_TMPDIR/ran"
    printf '#!/bin/sh\n: > "%s"\n' "$marker" > zzqq
    chmod +x zzqq
    for flag in --all --verbose --json; do
        PATH="$PATH:." run "$is" there "$flag" zzqq
        [ "$status" -eq 1 ]
        [ ! -e "$marker" ]
    done
}

@test "control characters in a path are stripped from errors" {
    dir="$BATS_TEST_TMPDIR/"$'\e]0;x\a'
    mkdir "$dir"
    echo "not a binary" > "$dir/zzqq"
    chmod +x "$dir/zzqq"
    PATH="$dir:$PATH" run ./is there zzqq --verbose
    [ "$status" -eq 1 ]
    [[ "$output" == *"]0;x/zzqq"* ]] || false
    [[ "$output" != *$'\e'* ]] || false
    [[ "$output" != *$'\a'* ]]
}
