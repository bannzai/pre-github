# One name for one thing

Do not give a second name to something that already has one: an account, a command, a Makefile target, a setting, a type, a file, or a term in a document. With two names a reader cannot tell which is authoritative, or whether they are the same thing.

- When renaming, change every reference (code, CI, scripts, documents, skills) and leave no alias or forwarding name behind
- Do not declare a type that only renames another (`type A = B`). A type that defines a new shape, or a partial type such as `Pick`, is not an alias
- In documents, use one term for one thing
- Aliases that an external tool provides may be used. A symlink is allowed where a tool only reads a fixed path (`CLAUDE.md` and `AGENTS.md`)

When a new field, table, file, or setting would take a name that already exists, first check whether both mean the same thing. If they do, keep one place for it instead of inventing another name. A different representation (an array or a table, a column or a file) does not make it a different thing.
