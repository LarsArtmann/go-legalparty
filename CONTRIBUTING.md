# Contributing

Thanks for your interest in contributing!

## How to Contribute

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Submit a pull request

## Development Setup

Run the following commands to set up your development environment:

    go test ./... -race
    golangci-lint run ./...

## Releasing

The release is manual; follow the order (each step has been skipped once and
had to be repaired after the tag):

1. Run the consumer suites (`invoices`, `company-master-data`,
   `cqrs-htmx/legalparty-model`) against this tree. A tightening here can
   turn one of their fixtures red.
2. Push `master` and wait for CI green on that exact commit.
3. Move the CHANGELOG `[Unreleased]` batch under
   `## [vX.Y.Z] - <tag date>`. The date is `date` at tag time, not the
   last commit's date. Bump the `SECURITY.md` version row.
4. Tag annotated, with the headline features in the message, and push the
   tag separately from the branch.
5. Create the GitHub Release with `--prerelease --verify-tag`; assemble
   the notes from the CHANGELOG section INCLUDING its heading and read
   them end to end before publishing.
6. Run `scripts/release-smoke.sh vX.Y.Z`: the tag must resolve through
   the public proxy and pass its headline assertions.
7. Check the pkg.go.dev page of the new version (it lags by hours) and
   record the release in the open status report by annotation.

## Reporting Issues

Please use GitHub Issues to report bugs or request features.
