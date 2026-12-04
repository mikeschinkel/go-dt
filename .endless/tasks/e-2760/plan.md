Add a CLAUDE.md at go-dt's repo root whose whole content is the single line `@AGENTS.md`, matching go-doterr's CLAUDE.md, so Claude Code sessions in go-dt load AGENTS.md (including the managed Endless block at its end).

In AGENTS.md, under "Commit & Pull Request Guidelines", replace the first bullet (the one asking for Conventional Commit subjects `feat:`, `fix:`, `chore:`) with a pointer: "Commit subjects follow Endless's convention; see `endless guide`." Leave the section's other bullets and the rest of AGENTS.md unchanged.

Commit both files on task/2760 in one commit with subject `E-2760: Add CLAUDE.md importing AGENTS.md`.
