# Store the value that is needed, not a code that stands for it

When deciding how data is stored (a database column, a setting, master data), store the value the processing really needs. Do not store a number, rank, or code of our own and look the value up in a table.

- Where an identifier or value decided elsewhere is needed (a URL, a commit SHA, an enum value of an external API), store that value itself
- "The value might change later" is no reason for a code in between. When it changes, rewrite the stored value
- A value of our own is fine only when it is a concept of the specification: shown to users, sorted by, or calculated with. Keep its mapping to other values in one place

A code in between adds a meaning that the specification does not have, its lookup table ends up in several places, and one of them is forgotten in an update.
