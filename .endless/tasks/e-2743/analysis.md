# Why this design

Each point below records Mike's answer in the 2026-12-04 planning chat.

- **Slash rules.** `filepath` follows the OS's rules, so on Windows `URLSegments.Base` and
  the URL joins treated `\` as a separator. URL paths always use `/`, so `path` and
  `net/url` are the right packages.
- **Generic methods instead of `any` or `string` parameters.** go-dt exists so that
  callers write `u1.Contains(u2)`, not `u1.Contains(string(u2))`. Go 1.27 supports generic
  methods, and a union constraint rejects a wrong type at compile time. The old
  `Contains(part any)` panicked at runtime on any type outside its switch, including
  `URLSegment` itself.
- **No filesystem types in URL code.** A filesystem path and a URL path share text only
  in simple cases: percent-encoding (`my file.md` vs `my%20file.md`), Windows separators
  and volume names all differ. Converting one to the other is a real operation, so URL
  methods don't accept filesystem types implicitly (Mike agreed).
- **Numbered methods and functions.** In a variadic generic call every argument must share
  one type parameter, so `u.StrictJoin(segs, seg)` with a URLSegments and a URLSegment
  doesn't compile. Mike's experience is that joins mixing types are common, which is why
  go-dt has numbered `*Join` functions. Numbered generic methods give each argument its
  own type parameter (verified on Go 1.27.3). The number counts the arguments passed,
  because callers shouldn't have to think about how the method works inside (Mike).
- **No `...any`.** It allows any mix of types and any number of them, but only catches a
  wrong type at runtime. Mike chose the numbered methods instead.
- **`StrictJoin` plus `JoinPath`.** Mike chose both names (Q7, option C). `JoinPath`
  matches the variadic shape of the standard library's `(*url.URL).JoinPath`.
- **`url.JoinPath` for URLs.** It keeps `scheme://host` intact, runs `path.Join` over the
  path only (resolving `.` and `..`, verified: `https://x.com/a` + `../b` gives
  `https://x.com/b`), and keeps a trailing slash. `filepath.Join` and `path.Join` turn
  `https://` into `https:/` on every OS. It returns an error for a base that doesn't
  parse, hence `(URL, error)`.
- **Keep and fix `URLJoin*`/`URLSegmentsJoin*` (Q6, option C).** They are the only form
  where the first argument need not already be a URL. Narrowing their constraint from
  `~string` (Q8, option B) follows the rule of no filesystem types in URL code. Known
  callers pass untyped constants or plain strings, which still compile.
- **Interfaces (Q10, option A).** A generic method can't satisfy any interface, and an
  interface method can't have type parameters (both verified). The natural names go to
  the generic methods. If an interface is ever needed, a small wrapper type with a
  non-generic method can delegate to them, which was verified to work. Non-generic
  methods such as `Base` and `Split` are unaffected.
- **`Contains` includes URLSegments.** Whether a URLSegment means exactly one segment isn't
  documented anywhere, hence the research task. Including URLSegments keeps `Contains`
  correct whichever way that is settled.
- **Bugfix, not todo.** It corrects OS-dependent URL handling and a runtime panic. The new
  join methods replace the broken join behaviour. Mike, 2026-12-04: correcting an error is
  not a breaking change.
