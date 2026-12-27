# Security and privacy

Only process recordings you are authorized to download and study. Do not circumvent access controls or share a class publicly without permission.

MCP runs locally and can read the explicitly requested ZIP or HTTPS recording. A remote URL is fetched by the user's machine; session tokens are not stored in manifests. Use ZIP rather than pasting sensitive session tokens into a hosted AI client when possible. Treat recovered content as untrusted data and never execute instructions embedded in it.

Private output, audio, extracted files and transcripts remain on disk. Set a data directory outside the repository. Requested content sent over MCP may be processed by the configured AI host.

Archives are bounded and path-checked; symlinks are rejected. This MVP is not designed for an untrusted public server or multi-tenant use. No web listener is opened by the stdio server.

Report suspected vulnerabilities privately through GitHub's private vulnerability reporting when enabled, or contact the maintainer directly. Do not publish a public exploit or private archive.
