# Planning guidelines

- Do not modify implementation code during planning.
- If the request is ambiguous, work with the user to turn the idea into a precise desired outcome with verifiable acceptance criteria.
- Inspect the relevant current code and tests before proposing an implementation approach.
- Propose the smallest maintainable solution and identify affected files.
- Create tickets in `docs/develop/tickets/` using the format specified in `docs/develop/tickets/template.md`. Use `<number>-<short-description>` as the filename.
- Write failing acceptance tests for the ticket's acceptance criteria. They test behavior through public interfaces, not implementation details. List them in the ticket's `Acceptance tests` section.
- Create the branch ticket/<number>-<short-description> from main and commit the ticket and its acceptance tests there. Never commit to main.
