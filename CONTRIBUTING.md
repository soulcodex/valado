# Contributing to Valado

Thanks for helping improve Valado. Keep each contribution focused and easy to
review.

## One pull request, one purpose

Give each pull request one coherent scope. Send unrelated fixes, refactors,
documentation updates, and features as separate pull requests.

## Describe the problem and the change

Write the pull request description in your own words. It should explain:

- the problem and why it matters.
- what the pull request changes, including its boundaries.
- the validation you actually ran and any limitations or untested cases.

Report the checks you performed rather than the checks you expect CI to run. If
a relevant check could not be run, say so and explain why.

## Understand and own the change

You may use AI tools to help implement a change. The result is still your
contribution: you need to understand what changed, why it is correct, and how it
affects the repository, and you take responsibility for the code, tests, and
documentation you submit.

Reviewers may ask how or why something works. Answer those questions yourself,
in your own words and without AI assistance, so the review reflects your
understanding.

## Run the relevant checks

Run the checks that apply to your change and include the results in the pull
request description. The [local quality tool setup](docs/dev/local-quality-setup.md)
covers tool versions, setup, and the direct check commands. The
[CI and release process](docs/dev/ci-and-release.md#local-validation) describes
the repository validation and its limits. TypeScript collector work follows the
[collector build, quality and test contract](docs/dev/collectors.md).

## Build from a checkout

With Go 1.27.4 installed, build the CLI directly:

```sh
go install ./cmd/valado
```

Make sure the Go binary directory (`go env GOBIN`, or `$(go env GOPATH)/bin`) is
on your `PATH`. For a checkout-local binary, use
`go build -o bin/valado ./cmd/valado` instead.
