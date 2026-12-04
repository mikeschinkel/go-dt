## Objective
Propose a definition for every exported go-dt type, based on how go-dt itself and the code that depends on it use the type.

## What a session needs to start
- Many types have no doc comment saying what a valid value is. E-2743 found nothing stating that a URLSegment is exactly one URL path segment, though that was probably the intent (Mike, 2026-12-04).
- Callers live in go-dt's sibling go-pkgs repos (go-fsfix, go-cliutil, go-cfgstore and others) and in gomion and xmlui.

## Success criteria
- Each exported type has a proposed definition, with the uses it rests on and any uses that contradict it.