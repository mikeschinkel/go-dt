go-dt had AGENTS.md but no CLAUDE.md, so Claude Code never loaded its rules. The go-pkgs convention (go-pkgs CLAUDE.md, "Agent instructions") is a CLAUDE.md holding an `@AGENTS.md` import; go-doterr's CLAUDE.md is exactly that one line.

AGENTS.md asked for Conventional Commit subjects, which conflicts with Endless's `E-<id>: verb-first summary` convention. Mike chose (in the planning chat) to replace the line with a pointer to `endless guide` rather than restate Endless's form: a restated copy would conflict again if the later endless-project task reconciling the two styles changes Endless's form, while a pointer cannot drift. Deleting the line outright was rejected because the section would then no longer say where the subject rule lives.

No "Memory is OFF" section is copied into CLAUDE.md: Mike's global CLAUDE.md already carries it and the brief does not ask for it.
