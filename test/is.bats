#!/usr/bin/env bats

@test "is --version" {
  run ./is --version
  [ "$status" -eq 0 ]
  [ "$output" = "0.14.3" ]
}

@test "is --help" {
  ./is --help
}

@test "is -h" {
  ./is -h
}

@test "COMP_LINE does not bypass checks" {
  run env COMP_LINE=x ./is os name eq nosuchos
  [ "$status" -eq 1 ]
}

@test "COMP_LINE does not bypass 4-arg checks" {
  run env COMP_LINE=x ./is var NOSUCHVAR_115 set
  [ "$status" -eq 1 ]
}

@test "bash completion" {
  run env COMP_LINE='./is o' ./is ./is o ./is
  [ "$status" -eq 0 ]
  [ "$output" = "os" ]
  run env COMP_LINE='is o' ./is is o is
  [ "$status" -eq 0 ]
  [ "$output" = "os" ]
}

@test "zsh and fish completion" {
  run env COMP_LINE='is o' ./is
  [ "$status" -eq 0 ]
  [ "$output" = "os" ]
}
