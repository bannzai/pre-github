# Keep well-known acronyms in upper case inside identifiers

- An acronym that prose writes in capitals (ID, URL, API, HTTP, JSON, HTML, UUID, SDK, UI) stays in capitals in the middle or at the end of a camelCase or PascalCase identifier: `userID`, `imageURL`, `parseJSON`, `fetchUserByID`
- At the start of an identifier it follows the case of the identifier: `id`, `idToken`, `urlString` in camelCase, `IDToken`, `URLSession` in PascalCase. snake_case stays `user_id`
- Names decided elsewhere are used as they are: SDK names, JSON keys of an external API, columns that already hold data
- Applies to new names. Rename existing ones only when asked

```go
// Bad
func fetchUserById(userId string) {}

// Good
func fetchUserByID(userID string) {}
```
