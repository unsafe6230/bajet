# Bajet — task runner.
#
#   just          list every recipe
#   just setup    install JS dependencies
#   just dev      run the application and its asset dev server
#   just verify   the gate that must pass before a change lands
#
# Generic recipes live in chassis/justfile and are pinned by
# scripts/chassis.manifest. Only what is specific to bajet belongs here.

set shell := ["bash", "-euo", "pipefail", "-c"]

[private]
default:
    @just --list

import 'chassis/justfile'

[doc('Seed the demo household; --reset wipes the configured database first.')]
[group('dev')]
demo-seed *args:
    ./scripts/demo-seed.sh {{ args }}
