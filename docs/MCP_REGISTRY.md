# MCP Bundle and Registry (release validation)

LectureMCP remains a local stdio server. The MCP Registry provides discovery metadata, not hosted inference or recording access.

## Package locally

Run from the source checkout using existing Go and Python:

    python3 scripts/package_mcpb.py --out dist-mcpb --version 0.3.0-beta.1

The script generates a single multi-platform, dependency-free Node launcher bundle with native Go core binaries (Windows x64, Linux x64/arm64, macOS x64/arm64) and a matching `server.json`. It includes MIT core notices and excludes the independent GPL runner, model weights, WASM and user data. The hash is computed on the final bundle. It does not publish or update settings.

Install the bundle only in a compatible host supporting MCPB. Choose an absolute private data directory, specify an existing FFmpeg path if needed, and optionally run multilingual TinyASR setup using the same data directory and portable CLI. The launcher checks/reuses the verified setup but never downloads software at startup. Not all MCP hosts support MCPB; use printed config from the portable core for other clients.

## Publish only after release verification

1. Build the candidate from the exact reviewed commit and pass native platform CI (and independent bundle runtime validation where available).
2. Upload the matching bundle and generated `server.json` as public GitHub Releases assets, after verifying the bundle SHA-256. Do not upload any recordings, session links, model or private files.
3. Verify the anonymously accessible asset bytes and namespace `io.github.SaneiyanReza/lecture-mcp`. Dispatch the **Publish MCP Registry metadata** workflow on main using the exact release tag. The workflow is manually triggered, owner/repository scoped, validates the public release, successful CI and package digest, verifies the pinned upstream registry publisher's Sigstore provenance, then uses GitHub OIDC (no new PAT or persistent secret).
4. Confirm the registry entry and the exact installation URL after publication. Treat errors as blockers; do not claim indexing, compatibility or successful publication without a readback.

References: [official MCP Registry](https://modelcontextprotocol.io/registry/about), [package types](https://github.com/modelcontextprotocol/registry/blob/main/docs/modelcontextprotocol-io/package-types.mdx), [GitHub OIDC workflow](https://modelcontextprotocol.io/registry/github-actions), [MCPB manifest](https://github.com/modelcontextprotocol/mcpb/blob/main/MANIFEST.md).

The Registry is currently a preview and client support varies. This documentation describes the release validation and publishing path starting with v0.2.0-beta.1; do not assume registration until the registry entry has been verified.
