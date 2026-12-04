FROM ghcr.io/paperclipai/paperclip:2026.1202.0@sha256:ab6ee18e02ff5ea985339753dff3c1d5aec0318f1024be8e450d6f5ea71c0c57

# Newer Claude Code versions change the setup-token prompt that this Paperclip release parses.
RUN npm install --global --no-audit --no-fund @anthropic-ai/claude-code@2.1.291 \
    && claude --version | grep -E '^2\.1\.291\b'
