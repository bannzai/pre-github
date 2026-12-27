# Test both sides of every entry in an allow or deny list

Applies to code that branches on an allow list, a deny list, or a pattern (command names, file names, extensions, regular expressions), in any language.

- For each entry added or changed, test one input that matches it and one that looks similar but does not match
- The input that does not match must be close to the entry: the same command name, the same extension, a string of the same shape. An unrelated input says nothing about where the boundary is
- If only one side can be written, the boundary is not decided yet. Read the documentation of what is being matched, decide, write both cases, then implement

With one side only, the tests pass whether the boundary is too wide or too narrow. A hook that refused the shell builtin `export` because it prints the environment also refused `export NODE_ENV=production`, which prints nothing, and no test noticed.

```sh
denied  "sh -c 'export'"                                # prints every variable
denied  "sh -c 'export -p'"                             # an option alone still prints
allowed "sh -c 'export NODE_ENV=production; npm start'" # an assignment prints nothing
```
