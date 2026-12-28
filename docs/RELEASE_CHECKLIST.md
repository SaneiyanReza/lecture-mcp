# Public beta release checklist

This document is a gate, not a claim of release readiness. The first public version should be Adobe Connect-focused: students/researchers using MCP clients to extract authorized recorded classes and create exam or presentation material.

## Product acceptance

- [ ] New user obtains a trusted core executable, resolves only required dependencies and attaches an AI host using the docs without editing source code; target under five minutes **excluding** download time for optional dependencies/models.
- [ ] A natural one-prompt request in each officially advertised AI host actually calls LectureMCP, retrieves all available evidence and produces the requested notes; evaluate examples, exercises, timestamps, role attribution and missing material; do not treat transport smoke as proof of this.
- [ ] Representative authorized lectures from different server configurations and archive formats (including voice, whiteboard, slides, screen share, missing content, multiple microphones); independent checking of the evidence. Use synthetic fixtures in public tests, never private educational data.
- [ ] Media-only experience does not require ASR; MP3/WAV and MP4 correct or explicit unavailable. Distinguish original screen motion from sampled still frames.
- [ ] Expired/forbidden links, download errors, invalid ZIP, cancellation, process interruption, resume/cache, ASR failure, dependency absence produce actionable status and preserve valid evidence. Do not promise complete reconstruction of unavailable bytes.

## Packaging, CI and privacy

- [ ] Native build/run/test on advertised OS and architecture. Core Windows/Linux native and macOS cross-build aren't the same as native macOS execution.
- [ ] Default Whisper setup and offline path tested. Any independently licensed engine has a documented compatible version and acquisition steps; no model/license bundling without review. If optional runner isn't available on a platform, don't advertise native support there.
- [ ] CI passes required tests with actual media dependencies in the environments used for supported scenarios. Check test skips rather than claiming they passed.
- [ ] `scripts/package_release.py` builds from a reviewed revision with explicit allowlist; verify checksums, archive extraction, executable startup, and docs. No raw classroom/archive logs, data or credentials in packages. Check embedded version and release tag consistency.
- [ ] Inspect complete Git history, tags, current tree, CI artifacts and Actions logs for session tokens, private URLs, account identifiers and classroom data **before** changing repository visibility. Remove or resolve exposure safely with owner approval; never assume ignoring files is sufficient.
- [ ] LICENSE MIT for original core; review THIRD_PARTY.md and all shipped assets/dependencies. Do not distribute independent GPL model/runtime as part of MIT package. No legal assurance from process boundaries alone.
- [ ] README/Persian docs describe actual supported scope, installation prerequisites, examples, limits, reporting and security. No unsupported claims, false testimonials or fake performance numbers.
- [ ] At least a few consenting external testers complete the one-prompt workflow. Record actual failure modes; avoid collecting their credentials or educational content.
- [ ] Owner approves the exact public candidate and visibility change; release beta with tag, artifacts and checksums, release notes and clear support scope.

The local package helper only creates archives in a chosen output folder; it does not push, create a tag or publish. Public-beta release is not proof of stability or complete platform parity.
