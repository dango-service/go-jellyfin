# Commit Conventions  -  go-jellyfin

Conventional Commits 1.0.0 specification for `go-jellyfin`.

---

## 1. Format

```text
<type>(<scope>)<!>: <description>
```

- **Type**: `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`, `revert`.
- **Scope**: Lowercase, e.g. `client`, `users`, `library`, `playback`, `webhook`, `design`, `github`.
- **Description**: Imperative, lowercase, no trailing period, maximum 72 characters.

---

## 2. Standard Commit Progression

1. `docs(design): establish architecture rules, public api spec, and scope for phase 0`
2. `feat(client): implement core client, transport, and jellyfin data models`
3. `feat(library,users): implement user management, views, items, and episode queries`
4. `feat(playback): implement active sessions and watched state mutations`
5. `feat(webhook): implement jellyfin webhook event parser`
6. `ci(github): add matrix test workflow, developer guidelines, and complete phase 5`

---

## 3. Invariants

- Atomic commits per logical change.
- Never `--amend` or `push --force`.
- Pure ASCII English descriptions.
