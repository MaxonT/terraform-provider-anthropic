---
name: backend-conventions
description: House rules for the backend monorepo — apply them to every change and review.
---

- TypeScript: strict mode, no default exports, zod at every trust boundary.
- Tests live next to the code as *.test.ts and run with `pnpm test`.
- Commits follow Conventional Commits; one logical change per PR.
See CHECKLIST.md before opening a pull request.
