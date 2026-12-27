---
paths:
  - "Makefile"
  - "**/Makefile"
---

# Makefile target names

| Target | What it does |
| --- | --- |
| `cli` | Builds the command and installs it to `~/.local/bin` |
| `web` | Builds the web service, starts it locally, and opens it |
| `build-<target>` | Only builds, without installing or starting |

Use these names when adding a target with one of these roles. Targets with another role (`verify`, `test`, `clean`) are free to keep their names. When renaming, follow `coding-rules-general-no-alias-names.md`.
