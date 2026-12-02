# The database is the only source for AI Empire's documents

The old ai-empire kept documents as Markdown in git with a database index and sync rules, which drifted. AI Empire's PRDs, designs and plans now live only in PostgreSQL as items with their own versions and trace links; Markdown and PDF exist only as exports. This makes the database the one copy of every document, so scheduled backups are mandatory (ST-10).

## Consequences

- This applies to documents AI Empire produces for projects. AI Empire's own development docs (`CONTEXT.md`, `docs/adr/`, `.scratch/`) are ordinary files in this repo.
