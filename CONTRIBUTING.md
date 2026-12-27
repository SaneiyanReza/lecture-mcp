# Contributing

Issues and PRs are welcome once the repository is public. Reproduce issues using synthetic or explicitly shareable fixtures. Never attach a private lecture, session URL, personal details, or credential to a report.

- Keep provider-specific parsing separate from the normalized manifest.
- Prefer small, testable changes and explain limitations.
- Run gofmt, go test ./..., go vet ./..., and the MCP smoke test.
- Add a regression test for new parsing behavior; do not check in generated audio, transcripts or recordings.
- By contributing, you agree that your original contribution is licensed under the repository's MIT license.
