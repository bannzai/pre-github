# No personal information or secrets in the repository

This repository is public. Phone numbers, home addresses, personal email addresses, real names, API keys, and tokens never go into files, commit messages, issue or pull request text, or CI artifacts.

- Before each commit, push, and pull request, read the diff, the commit message, and the pull request body for them. Addresses, names, and email addresses cannot be found reliably by a pattern
- Test data uses reserved values: `example.com` for domains and email addresses, and values that are obviously made up for tokens
- Before writing a response of an external API to a file, check that it holds no personal information
- If a secret was committed, removing it in a later commit is not enough. Stop and report it, showing the value masked, so that it can be revoked
- Do not describe the contents of private repositories here
