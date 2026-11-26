# Performance benchmark

This manual benchmark records correctness-first evidence for Valado's offline Go analysis. The
machine-readable corpus identity, policy, environment, and raw measurements live in
[`benchmarks/corpus.yaml`](../../benchmarks/corpus.yaml). The normal Go test suite does not read or
fetch this corpus.

## Recorded result

The corpus is MIT-licensed `github.com/yuin/goldmark/v2` at commit
`c3f939122ba4dd6f80e05043ad195b82e77fcb41` (`v2.1.16`). The archive SHA-256 is
`021d27d2c9e80866b38f7de829e2ddd5ad84de84211bb6443aec72813c373da7`. The selected module has no
external requirements. Its root `./...` selects 11 packages; `_benchmark/go` is excluded as an
underscore-prefixed nested module and is not loaded.

The benchmark analyzed the corpus directly at its extracted root, without a workspace wrapper.
Both correctness commands passed twice with identical JSON:

- `config check`: `pass`, 11 source units, 9 target units, 125 edges, 0 incomplete.
- `check`: `pass`, 11 units, 125 edges, 0 violations, 0 incomplete, 0 invalid policy.
- Stable `check` JSON SHA-256:
  `8f832ea7a80695b6900c3bfe0c5f3f102605234e1e957ec9019899f307e44547`.
- Policy hash: `4241cd72a88d040051f76d3d9250d57f15e6e70b9d7a852c0a6cd27ebaed904f`.

Measurements were taken with `/usr/bin/time -l` on the exact CLI binary built from Valado commit
`7171d8f5c54f9e096dfa84fbe3d0e6e1f24c4824` with Go 1.27.4 on an Apple M5 running Darwin 25.5.0
arm64. Three cold/warm pairs were recorded. Every run returned the same `check` JSON.

| Cache | Repeat | Wall seconds | Max RSS bytes | Units/s | Edges/s |
| --- | ---: | ---: | ---: | ---: | ---: |
| cold | 1 | 0.46 | 35454976 | 23.91 | 271.74 |
| warm | 1 | 0.09 | 36503552 | 122.22 | 1388.89 |
| cold | 2 | 0.22 | 36880384 | 50.00 | 568.18 |
| warm | 2 | 0.09 | 35897344 | 122.22 | 1388.89 |
| cold | 3 | 0.21 | 36274176 | 52.38 | 595.24 |
| warm | 3 | 0.09 | 36372480 | 122.22 | 1388.89 |

Cold runs varied from 0.21 to 0.46 seconds. "Cold" here means only a fresh Go build/list cache; the
operating-system page-cache state was not controlled or measured and may already have been warmed
by the correctness runs. Warm Go-cache runs were stable at 0.09 seconds.

Throughput uses `summary.units` (11) divided by measured `real` seconds and `summary.edges` (125)
divided by the same wall time. The timer resolution is 0.01 seconds, so these values are coarse and
should not be compared as precise throughput across machines.

## Reproduce

The benchmark requires an externally installed Go 1.27.4, `curl`, `shasum`, `python3`, and
`/usr/bin/time` from macOS. Repository validation additionally uses `rumdl` 0.3.5. Network access is
needed only for the archive downloads. Use a fresh temporary directory, run the command blocks in
one shell so `WORK`, `CORPUS`, and the binary path remain set, and ensure `TMPDIR` is set.

```sh
set -eu
WORK=$(mktemp -d "$TMPDIR/valado-benchmark.XXXXXX")
URL=https://codeload.github.com/yuin/goldmark/tar.gz/c3f939122ba4dd6f80e05043ad195b82e77fcb41
EXPECTED=021d27d2c9e80866b38f7de829e2ddd5ad84de84211bb6443aec72813c373da7
mkdir -p "$WORK/acquire" "$WORK/extract" "$WORK/bin"
curl --fail --silent --show-error --location --max-time 60 \
  --output "$WORK/acquire/goldmark.tar.gz" "$URL"
printf '%s  %s\n' "$EXPECTED" "$WORK/acquire/goldmark.tar.gz" | \
  shasum -a 256 -c -
curl --fail --silent --show-error --location --max-time 60 \
  --output "$WORK/acquire/goldmark.redownload.tar.gz" "$URL"
printf '%s  %s\n' "$EXPECTED" "$WORK/acquire/goldmark.redownload.tar.gz" | \
  shasum -a 256 -c -
cmp "$WORK/acquire/goldmark.tar.gz" "$WORK/acquire/goldmark.redownload.tar.gz"
shasum -a 256 "$WORK/acquire/goldmark.tar.gz" "$WORK/acquire/goldmark.redownload.tar.gz"
```

Both `shasum -c` checks must print `OK`, and `cmp` must succeed, before extraction. Before
extraction, inspect the archive and accept only the single
`goldmark-c3f939122ba4dd6f80e05043ad195b82e77fcb41` root, with no absolute paths, `..` traversal,
symlinks, hardlinks, devices, or FIFOs. Then extract into the empty directory.

```sh
set -eu
tar -xzf "$WORK/acquire/goldmark.tar.gz" -C "$WORK/extract"
CORPUS="$WORK/extract/goldmark-c3f939122ba4dd6f80e05043ad195b82e77fcb41"
```

Verify the module and license, then confirm the offline package closure. The selected package count
must be 11 and the `_benchmark/go` module must not appear.

```sh
set -eu
cd "$CORPUS"
cat go.mod
printf '%s  %s\n' \
  c1d6f653c38c80294dc7994647ba0dcc508ce64a86996303c804efa2f7982bff \
  "$CORPUS/LICENSE" | shasum -a 256 -c -
GOPROXY=off GOTOOLCHAIN=local GOFLAGS=-mod=readonly GOWORK=off go list ./...
GOPROXY=off GOTOOLCHAIN=local GOFLAGS=-mod=readonly GOWORK=off \
  go list -deps -f '{{if not .Standard}}{{.ImportPath}}{{end}}' ./...
```

Write the validation policy at the corpus root. The descriptor repeats the same block as data;
this copy is the exact measured file and must end with a single newline. Its SHA-256 is
`f24f81bf1cd4a1bff84497dee03779197e7e5ba9ada0841fb19253643b4bd1c4`. The policy selects the
complete root with `**` and allows project and standard-library dependencies within the single
declared component.

```sh
set -eu
cat > "$CORPUS/valado-benchmark.yaml" <<'YAML'
apiVersion: valado.soulcodex.link/v1alpha1
components:
  corpus:
    paths:
      - "**"
rules:
  - id: corpus-internal
    from: corpus
    allow:
      components:
        - same: corpus
      kinds:
        - project
        - standard-library
limits:
  max_findings: 100
YAML
printf '%s  %s\n' \
  f24f81bf1cd4a1bff84497dee03779197e7e5ba9ada0841fb19253643b4bd1c4 \
  "$CORPUS/valado-benchmark.yaml" | shasum -a 256 -c -
```

Build Valado from the recorded commit in a clean checkout. Tracked or untracked changes can
alter the build or its embedded version information, so use a separate clean checkout rather than
deleting files in a dirty one.

```sh
set -eu
cd /path/to/valado
test "$(git rev-parse HEAD)" = 7171d8f5c54f9e096dfa84fbe3d0e6e1f24c4824
test -z "$(git status --porcelain=v1 --untracked-files=all)"
GOPROXY=off GOTOOLCHAIN=local GOFLAGS=-mod=readonly GOWORK=off \
  go build -trimpath -o "$WORK/bin/valado" ./cmd/valado
shasum -a 256 "$WORK/bin/valado"
```

The recorded binary SHA-256 is
`30be0a9781068811fcedc2e8fece04a8e63d522d08cf667d26d89674f5f01167`. Build IDs may differ if the
build environment differs, so the commit and command identify the binary even when its hash does
not.

Run both correctness commands twice before timing, with a fresh `HOME` for each repetition. The
`set -eu` block stops on a nonzero exit or failed byte comparison. The parsed JSON must contain the
exact complete pass fields, and the two outputs of each command must be byte-identical. Do not start
timing unless `cmp`, the recorded check digest, and the assertions pass.

```sh
set -eu
mkdir -p "$WORK/tmp"
for rep in 1 2; do
  home="$WORK/home-correct-$rep"
  mkdir -p "$home"
  HOME="$home" TMPDIR="$WORK/tmp" GOPROXY=off GOTOOLCHAIN=local \
    GOFLAGS=-mod=readonly GOWORK=off \
    "$WORK/bin/valado" config check "$CORPUS" --config valado-benchmark.yaml \
      --format json > "$WORK/config-check-$rep.json"
  HOME="$home" TMPDIR="$WORK/tmp" GOPROXY=off GOTOOLCHAIN=local \
    GOFLAGS=-mod=readonly GOWORK=off \
    "$WORK/bin/valado" check "$CORPUS" --config valado-benchmark.yaml \
      --format json > "$WORK/check-$rep.json"
done
cmp "$WORK/config-check-1.json" "$WORK/config-check-2.json"
cmp "$WORK/check-1.json" "$WORK/check-2.json"
printf '%s  %s\n' \
  8f832ea7a80695b6900c3bfe0c5f3f102605234e1e957ec9019899f307e44547 \
  "$WORK/check-1.json" | shasum -a 256 -c -
python3 - "$WORK" <<'PY'
import json
import pathlib
import sys

work = pathlib.Path(sys.argv[1])
expected_hash = "4241cd72a88d040051f76d3d9250d57f15e6e70b9d7a852c0a6cd27ebaed904f"
expected_api = "valado.soulcodex.link/v1alpha1"


def load(name):
    return json.loads((work / name).read_text())


for rep in (1, 2):
    config = load(f"config-check-{rep}.json")
    assert config["apiVersion"] == expected_api
    assert config["kind"] == "ConfigCheckResult"
    assert config["result"] == "pass"
    assert config["findings"] == []
    assert config["policyHash"] == expected_hash
    summary = config["summary"]
    assert (summary["units"], summary["edges"]) == (11, 125)
    assert (summary["violations"], summary["incomplete"]) == (0, 0)
    assert (summary["invalidPolicy"], summary["truncated"]) == (0, False)
    components = config["report"]["components"]
    assert len(components) == 1
    assert (components[0]["sourceUnits"], components[0]["targetUnits"]) == (11, 9)

    check = load(f"check-{rep}.json")
    assert check["apiVersion"] == expected_api
    assert check["kind"] == "CheckResult"
    assert check["result"] == "pass"
    assert check["findings"] == []
    assert check["policyHash"] == expected_hash
    summary = check["summary"]
    assert (summary["units"], summary["edges"]) == (11, 125)
    assert (summary["violations"], summary["incomplete"]) == (0, 0)
    assert (summary["invalidPolicy"], summary["truncated"]) == (0, False)

print("correctness JSON complete and valid")
PY
```

Record cold and warm runs. The adapter preserves only selected operating-system variables and
passes `HOME` to the Go tool, so `GOCACHE` and `GOMODCACHE` derive from `HOME`. A cold run uses a
fresh empty `HOME`; a warm run reuses that `HOME`. Repeat with two more fresh `HOME` directories.

```sh
set -eu
run() {
  cache=$1
  rep=$2
  home="$WORK/home-pair-$rep"
  mkdir -p "$home" "$WORK/tmp"
  HOME="$home" TMPDIR="$WORK/tmp" GOPROXY=off GOTOOLCHAIN=local \
    GOFLAGS=-mod=readonly GOWORK=off \
    /usr/bin/time -l -o "$WORK/time-$cache-$rep.txt" \
    "$WORK/bin/valado" check "$CORPUS" --config valado-benchmark.yaml \
      --format json > "$WORK/result-$cache-$rep.json"
}

run cold 1
run warm 1
run cold 2
run warm 2
run cold 3
run warm 3
for name in cold-1 warm-1 cold-2 warm-2 cold-3 warm-3; do
  file="$WORK/result-$name.json"
  test -f "$file"
  printf '%s  %s\n' \
    8f832ea7a80695b6900c3bfe0c5f3f102605234e1e957ec9019899f307e44547 \
    "$file" | shasum -a 256 -c -
done
```

All six result files must print `OK` for the recorded JSON SHA-256 before accepting metrics. Read
`real` and `maximum resident set size` from each time file. The descriptor repeats the same policy
block as data; verify the policy file hash before timing.

## Measurement limits

`/usr/bin/time -l` reports the `wait(2)` rusage summary for the timed process and all its
waited-for children. Its maximum resident set size is the maximum process RSS in that tree, not the
sum of resident memory across processes. Control runs reflected a 200 MiB descendant allocation and
reported about one 120 MiB allocation when two ran concurrently. The metric excludes unrelated host
processes and is not a system-wide or total-application memory measurement.

The source-controlled queue capacity is 4096 records, configured in
`internal/application/check/check.go` and `internal/application/configcheck/check.go`, and allocated
as a bounded channel in `internal/application/analysis/verifier.go`. It is a static capacity, not
measured occupancy. The existing `TestQueueBackPressureIsBounded` and
`TestSlowConsumerProducesIncompleteBackPressure` tests prove back-pressure behavior, not corpus
occupancy. This benchmark does not instrument queue occupancy, does not claim the corpus saturates
the queue, and does not claim total application memory is bounded.

The result is single-host evidence for a small corpus with 0.01-second timer resolution. Cold
Go-cache runs varied from 0.21 to 0.46 seconds, while warm runs were 0.09 seconds. It is not a
cross-platform performance target or a memory-bound proof.

## License attribution

Goldmark is Copyright (c) 2019 Yusuke Inuzuka and distributed under the MIT License. The benchmark
leaves the original corpus source files unchanged and adds only a temporary policy file at the
extracted root; the LICENSE file remains with that tree. The archive is not vendored into this
repository.
