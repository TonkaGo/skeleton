# Vite and SCSS

| Source in `default/` | Used by |
| --- | --- |
| `main.js`, `template.scss` | public pages and Studio previews |
| `editables.js`, `editables.scss` | editing in the Studio only |
| `email.scss`, `emails/` | email templates |

Docker builds this folder with the project: `bash scripts/update.sh`.

For a local server build it here and restart the server:

```bash
bun install --frozen-lockfile
bun run build:layout   # website
bun run build:email    # website and emails, needs Inky
```

Files of the build are public. Never store credentials in them.

[Guide: styles, scripts, emails and a second website](https://docs.tonkago.com/Core/frontend/)
