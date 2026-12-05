# Format

- Use multi-line format: a summary line, a blank line, then a body of 2-5 bullet points
- Use a single line only when the change is trivial and fully described by the summary
    (for example a typo fix, a version bump, or a one-line config change)
- Add scope in parentheses after the type
- Each bullet describes a distinct change or reason; do not repeat the summary
- Use maximum 120 characters per line

## Example

```
feat(api): add user authentication system

- Implement JWT token-based authentication
- Add password hashing with bcrypt
- Create middleware for protected routes
- Include user session management
```
