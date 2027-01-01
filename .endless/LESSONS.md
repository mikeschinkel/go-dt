# Lessons Learned

A capture log of corrections, newest last. Entries are appended by
`endless lesson write`, which commits this file on the main checkout as it
writes — so recording a lesson never waits on a task landing, and never
dirties a worktree.

## Format

```
### [YYYY-MM-DD] One-line summary
<the lesson — what went wrong, why, and the rule that replaces it>
- **Project**: <project>
```

---

## Entries

### [2026-10-28] Read the rendering code before explaining why a view omits something
In go-dt ES-1369 (2026-10-27) Mike asked why E-2445's 'should follow' link to E-2444 showed no '->' in session status. I answered from the --help text that the graph draws only blocks links. Mike corrected me: '->' for precedes exists and he had seen it work. Reading internal/sessionstatuscmd/graph.go and internal/monitor/session_graph.go showed the real cause (a precedes predecessor stewarded by another session never entered the node set), filed as endless E-2455. Next time, trace the code and the stored rows before explaining a display's behaviour, rather than inferring from help text.
- **Project**: go-dt

### [2026-10-28] Agree exported API changes with Mike before making them
In go-dt E-2431 (2026-10-26) I fixed a recursion bug in dtx.ParseOSPathSegment by moving its body into an unexported helper taking the GOOS, and described it as 'refactor the dispatch logic to take the OS as a parameter'. Mike said he does not want his public APIs changed without first discussing and agreeing on it. The exported signature had not changed (apidiff clean), but the wording read as if it might. Before editing his published packages, check whether anything exported changes; if it does, propose it first; if not, say 'exported API unchanged, apidiff clean'.
- **Project**: go-dt

### [2026-10-29] Plan a task's verify suite as verify.toml; verify.sh suites are obsolete
While planning go-jsonxtractr's E-2432 (2026-10-29) I proposed a verify.sh sourcing _harness.sh, copying what E-2431 did. Mike: 'That is obsolete. Should all be verify.toml now.' Write per-task suites as verify.toml checks.
- **Project**: go-dt

### [2026-10-29] Fold adjacent work into the open task instead of listing it out of scope; ED-1550
While planning go-jsonxtractr's E-2432 (2026-10-29) I listed the repo's Makefile conversion, raising Go to 1.27, and main's uncommitted doterr.go and staged .endless/config.json as out of scope. Mike: 'Seriously? You want me file another task to do that? See ED-1550.' An exclusion with no owning task just creates a future filing. Under ED-1550, small adjacent work in the same repo goes into the task being planned; exclude only what an existing open task already owns, and name that task.
- **Project**: go-dt

### [2026-10-30] Write release descriptions in active voice
While handing off E-2499's release tags for go-dt, I wrote release descriptions in passive or subjectless form ("Minimum Go version raised to 1.27"). Mike pointed out that this is passive voice, which he was taught is poor writing, especially in technical writing. Write release descriptions in active voice, with the release as the subject: "Raises the minimum Go version to 1.27." Whether this becomes a general writing rule is still open; Mike raised it as a possible mandate in his global Claude instructions.
- **Project**: go-dt

### [2026-10-30] Code-format literals in release descriptions
While handing off E-2499's release descriptions for go-dt, I wrote version numbers, env settings and identifiers as plain text (1.27, GOEXPERIMENT=jsonv2, reflect.Pointer). Mike wants them code-formatted in release descriptions, because the description becomes the GitHub release body, which renders Markdown: `1.27`, `GOEXPERIMENT=jsonv2`, `reflect.Pointer`.
- **Project**: go-dt

### [2026-11-05] Name a parameterized variant of a function With<Thing>, with the thing as the last parameter
While planning go-dt E-2562 (2026-11-05), Mike renamed dtx's unexported parsePathSegmentForOS(goos, s string) to the exported ParseOSPathSegmentWithOS(s, goos string). His reasons: 'With<Thing>' is the more common idiom than 'For<Thing>'; the extra thing is passed after the base function's own parameters, not before; and when a base function exists (ParseOSPathSegment), adding 'WithOS' to its name is the standard pattern he uses for the variant that takes the thing explicitly. Apply this when adding a variant of an existing function that takes one more input: keep the base name, append With<Thing>, and put the new parameter last.
- **Project**: go-dt

### [2026-11-10] go-dt types embrace constraints; never widen one to fit a new value
While planning E-2567 (EmailAddress/Mailbox in go-dt), I offered Q2 as a binary: have EmailAddress.Domain() return dt.InternetDomain after widening InternetDomain's doc to cover localhost and IP literals, or return string. Mike called it a false binary: both options violate go-dt's purpose. A go-dt type exists to carry specific constraints, so widening it weakens its value. When a value falls outside a type's constraints, propose additional constrained types (e.g. IPv4Address, IPv6Address, LocalHostname, InternetDomain) plus a broader type that any of them can be cast to (e.g. Hostname). Mike's bar for go-dt: what almost everyone would accept as correct, as if it could live in golang.org/x.
- **Project**: go-dt

### [2026-11-10] go-dt must stay backward compatible with every release; 'no callers I can see' is not evidence
While planning E-2567, I argued that tightening dt.InternetDomain was safe because nothing in go-pkgs used it. Mike replied that it breaks no callers I can see, and that go-dt should stay backward compatible with all releases unless there is a VERY STRONG reason to break. go-dt is meant for broad adoption, so unseen consumers count. Treat any change to an exported go-dt type's meaning or accepted values as a compatibility question, not one a local grep can settle.
- **Project**: go-dt

### [2026-11-10] Prefer the RFC's own term when naming go-dt types and concepts
While planning E-2567, I coined working definitions for 'label' and 'address literal' and proposed type names of my own. Mike said that if an RFC defines a term, there is a 99% chance he wants THAT term, because it is standardized. The caveats are impossible-to-resolve conflicts between RFCs, or a term also used in other relevant contexts, where he probably wants <adjective><std_term>. Also check the RFCs that updated or are referenced by the one cited (e.g. RFC 952 behind RFC 1123), not just one.
- **Project**: go-dt

### [2026-11-10] During needs-plan discussion, flesh out the space before deciding
While working through E-2567's open questions, after Mike reframed one question as a family of constrained types, I came back with seven sub-questions with recommendations plus a 'Decided without asking' list. Mike said I was jumping too quickly to locking in decisions before we had a chance to flesh out what should be decided. When Mike reopens a question's framing, explore and present the ground (terms, sources, constraints) first, and hold back recommendations and auto-decisions until he signals the space is mapped.
- **Project**: go-dt

### [2026-11-10] When Mike proposes a Go type alias, he means one constraint set under a context-specific name
While planning E-2567's type family, Mike said he could accept EmailDomain if it were an alias of InternetDomain. I answered that an alias carries no constraint of its own. Mike said I missed the point: he believed the two types had exactly the same constraints, and an alias lets different contexts use the name that reads best for them. Address the question he is asking, which is whether the constraint sets are actually equal, before explaining Go alias semantics.
- **Project**: go-dt

### [2026-11-10] In Mike's Go standards a New*() constructor never returns an error
While planning E-2567, I sketched dt.NewEmailAddress(local, host) for go-dt, which would have to fail on bad input. Mike said that in his Go standards New*() constructors should never generate an error. A constructor that can fail takes another name; Mike suggested Make*(), e.g. dt.MakeEmailAddress(EmailLocalPart, Hostname) (EmailAddress, error), and preferred deferring it because ParseEmailAddress covers the same need.
- **Project**: go-dt

### [2026-11-10] Go 1.27 has generic methods; check current Go docs before stating a language limit
While planning E-2567's HostPort type, I told Mike that Go methods can't take type parameters, so HostPort.Port() couldn't be generic. Mike replied that my training is dated and pointed to https://go.dev/blog/generic-methods: Go 1.27 adds methods with their own type parameters, e.g. func (List[E]) Map[R any](f func(E) R) List[R]. Interface methods still cannot declare type parameters, and a generic method cannot help a type satisfy an interface. go-pkgs targets go 1.27.0, so generic methods are available. Verify a claimed Go language limitation against current go.dev docs before presenting it.
- **Project**: go-dt

### [2026-11-11] Attribute a trade-off to the actual cause, and check pros against Go's conversion rules
While planning E-2567, I compared a go-dt interface (option B) with a function type (option C) for the public-suffix hook and gave B the con 'unknown TLDs still pass'. Mike asked why a method could not do what a closure can. He was right: the limit came from the method signature I had copied from cookiejar.PublicSuffixList, which returns no 'listed' flag, not from method versus closure. In the same message I claimed a typed DisplayName argument would guarantee a valid Mailbox; Mike showed NewMailbox(DisplayName("&^*&^A!@@"), ...) compiles, because any string converts to a go-dt string type. Name the real cause of each con, and do not claim a go-dt type guarantees validity, since conversion bypasses Parse.
- **Project**: go-dt

### [2026-11-11] A con shared by every option is not a con of one option
While asking how a dt.Mailbox is built for E-2567, I listed 'nothing checks a struct literal' as a con of the ParseMailbox-plus-struct-literals option only. Mike pointed out that the same con applies to every option (MakeMailbox, NewMailbox+Initialize, and Validate if it isn't called), because Mailbox's fields are exported. The needs-plan rules already exclude cons that apply equally to every option; check each con against the other options before listing it.
- **Project**: go-dt

### [2026-11-11] Mike's Go standards avoid iota for enum constants
While planning E-2567, I sketched a PublicSuffixKind enum with iota. Mike said his standards avoid iota: if the values are ever stored in a database and the constants are accidentally reordered, the stored data becomes corrupt. Give each constant an explicit value.
- **Project**: go-dt

### [2026-11-11] Search for every occurrence before reporting a stale name fixed
In E-2596 (go-dt), I found EntryPath.Status's doc comment naming the nonexistent FlagDontFollowSymlinks, fixed that one comment, and wrote 'fixes the doc comment' in the commit and reconcile note. When Mike asked how I fixed it, a git grep showed four more Status doc comments with the same stale name. Before claiming a stale identifier or wording is fixed, git grep the repo for every occurrence and fix or list them all, so the report doesn't overstate the fix.
- **Project**: go-dt

### [2026-11-12] Type go-dt Args fields that hold domain values
Working on E-2567 (go-dt host/email types), I made ParseInternetDomainArgs.RejectedSuffixes and AcceptedSuffixes []string for caller convenience and to match the string-based PublicSuffixClassifier hook, without asking. Mike agreed they should be []HostDomainName: go-dt exists so domain values carry types, untyped literals convert anyway, and a field's type documents what belongs there even though nothing validates it. In go-dt, when a new exported field or parameter holds a value one of go-dt's types describes, use that type, or ask before picking string. Signatures that mirror an external API (like x/net's publicsuffix) can stay string.
- **Project**: go-dt

### [2026-11-12] Go stdlib/x signatures are not a precedent for go-dt types
Working on E-2567, I kept PublicSuffixClassifier.ClassifyPublicSuffix(domain string) untyped because x/net's publicsuffix uses string, and my previous lesson said signatures mirroring an external API could stay string. Mike corrected this: the Go team's code does not use domain types, so citing it as the standard to emulate does not apply to go-dt. This supersedes that part of the lesson 'Type go-dt Args fields that hold domain values'. Mike's rule: Parse* functions (almost) always take a string, because parsing by definition starts from a string. Anything that is not a parser takes and returns go-dt types where one fits. If a non-parser overlaps a parser enough, consider whether it should be a parser instead.
- **Project**: go-dt

### [2026-11-12] A method's name must match its return type out of context
Working on E-2567, I proposed having ASCIIToer.ToASCII return HostDomainName. Mike rejected it: read with no other context, ToASCII() converts a value to an ASCII string, so it should never return a HostDomainName. If a method returns a domain type, its name should say so (Mike suggested ToASCIIHostDomainName). Applies to go-dt hook and conversion method names.
- **Project**: go-dt

### [2026-11-12] go-dt pre-v1 versioning: patch bump unless breaking
While planning E-2598 I said go-dt's next release should be v0.8.0 because E-2567 added new API, citing Go's convention of a minor bump for new API. Mike corrected this: his standard for pre-v1.0 packages is a patch bump (v0.7.1 to v0.7.2) when nothing breaks, and a minor bump only for breaking changes. Otherwise almost every change becomes a minor bump and versions run to v0.161.0. Check for breaking changes (the exported API diff against the last tag) before proposing a version.
- **Project**: go-dt

### [2026-11-13] Restate what each lettered option means when asking Mike to pick one
While settling E-2600 and its follow-ups, I asked 'file dt.Version with A or B?', where A and B had been defined several screens earlier. Mike answered B but meant A: he said the options had often scrolled out of view and he was going by memory. So, in any question that asks him to pick a lettered option, restate each option in a few words beside its letter, and when an answer contradicts what he wrote in the same message, confirm before acting on it.
- **Project**: go-dt

### [2026-11-13] Give Parse functions a pointer Args parameter even when no options exist yet
Planning E-2619 (ParseVersion, ParseSemVer), I proposed parsers taking only the string, since no options were needed. Mike wants a pointer to an Args struct as the last parameter anyway, so adding an option later never changes the signature. Nil means defaults.
- **Project**: go-dt

### [2026-11-13] Code comments explain why a design choice was made
While planning E-2619 (Version, SemVer, VersionLabel), Mike added that comments in the code need to explain why we chose what we did, not only what the code does. When a plan settles design choices with him, include an item requiring that doc comments give each choice's reason (for example, why a rule rejects something, or where an ordering comes from).
- **Project**: go-dt

### [2026-11-14] Give each go-dt example module a unique module path
In go-dt, while adding examples/hook_adapters (E-2598), I named its module 'example' like examples/basic_usage. GOWORK=off builds passed, but 'just work' lists every go.mod in go.work, and Go refuses a workspace where a module path appears twice ('module example appears multiple times in workspace'), so just test-unit, lint and examples all failed. Name a new example module example/<dir> and run just work + just examples before committing.
- **Project**: go-dt

### [2026-12-01] Define a term before using it in a planning question
Planning E-2708 (go-dt version types), I wrote 'Under the trimmed rule' in an options list; Mike had to ask what 'trimmed rule' meant. It was my own shorthand for the agreed subset in the task context. Use the user's words or define the term inline in the question, as the planning rules require.
- **Project**: go-dt

### [2026-12-01] Check a decision's status before citing it
Planning E-2708, I cited ED-1678 (version constraints incubate in dtx) as if accepted and raised a conflict from it; it was rejected, and E-2707 had already moved VersionConstraint to go-versions. Run 'endless decision show ED-NNNN' before quoting a decision, since the show output states whether it is authoritative.
- **Project**: go-dt

### [2026-12-01] Validated go-dt types: accessors assume validity, absent is not invalid
Planning E-2708, I recommended (int, ok bool) returns for Version.Major/Minor/Patch, arguing 0 hides 'invalid'. Mike corrected that I conflated two states: a dt type's value is validated by its Parse function (or hard-coded), so invalid text is handled at the parse error upstream (the parse-to-validated-type style he credits to Bill Kennedy, Ardan Labs). Plain zero for an absent position is fine; Numbers() distinguishes absent from 0. What does need care is making Parse reject anything the accessors cannot represent (e.g. numbers that overflow).
- **Project**: go-dt

### [2026-12-02] Agent sessions cannot dispatch GitHub Actions workflows
While releasing go-dt v0.8.0 (E-2718), gh workflow run release.yml failed with HTTP 403 'Resource not accessible by personal access token': the session's gh uses the fine-grained PAT in GITHUB_TOKEN, which lacks Actions write. The keyring login (repo scope) could dispatch, but the agent should not bypass the env token on its own. Hand Mike the exact dispatch command (env -u GITHUB_TOKEN gh workflow run ... via the ! prefix), then watch the run with gh run watch, which the PAT allows.
- **Project**: go-dt

### [2026-12-04] Commit dates don't show when work happened in go-pkgs' 2025 history
While planning E-2740 (restore go-dt APIs dropped in 7e9f6fb), I argued that Escapes() couldn't have replaced HasDotDotPrefix because Escapes was committed 13 days after the removal. Mike pointed out that he committed irregularly then and had no good commit workflow, so work from that period may have been written long before or after its commit date. Don't use the order of commits in that period to settle which change caused which; say the history can't settle it.
- **Project**: go-dt

### [2026-12-04] go-dt's DirPath, Filepath and EntryPath may be relative
While planning E-2740, I dismissed adding a method to DirPath, Filepath and EntryPath because those types are 'usually absolute'. Mike pointed to their doc comments: Filepath is 'an absolute or relative filepath', DirPath 'an absolute or relative filesystem directory path', and EntryPath can be either. Read a go-dt type's doc comment before arguing from what values it usually holds; judge a method by every value the type allows.
- **Project**: go-dt

### [2026-12-04] go-dt methods take go-dt types, not string
While planning E-2743 (URLSegment.Contains), I proposed Contains(substr string) bool so the compiler would catch wrong types instead of a runtime panic from an 'any' type switch. Mike rejected it: requiring callers to write u1.Contains(string(u2)) instead of u1.Contains(u2) is the exact problem that motivated go-dt. For go-dt's own types, look for a signature that accepts the domain types directly (e.g. a generic method with a ~string constraint) rather than falling back to string parameters.
- **Project**: go-dt

### [2026-12-04] Don't claim how often something happens without evidence
While planning E-2743 (URL.JoinPath shape), I recommended a variadic generic method because 'mixing two different typed variables in one join is rare' and stated it without evidence. Mike called it a Hitchens's razor violation: his experience says mixing types in a join is common, which is exactly why go-dt has numbered *Join funcs with independent type parameters. Before weighing an option on how often a usage happens, cite evidence (call sites, the reason the existing API exists) or say the frequency is unknown.
- **Project**: go-dt

### [2026-12-04] Don't argue for decoupling tasks to unblock work sooner
While planning E-2740 (go-dt), E-2743 also turned out to break go-dt's API. I recommended separate releases (v0.9.0 then v0.10.0) so gomion would be unblocked sooner, arguing that minor bumps cost little before v1. Mike chose one release carrying both, and said I constantly pick wrong when I argue for decoupling tasks. When tasks touch the same release or the same code, don't recommend splitting them apart for speed; recommend coupling them, and present decoupling only as an option with its real costs.
- **Project**: go-dt

### [2026-12-04] File a release task rather than tag inside a work task
While planning E-2740 (restore go-dt APIs), the brief and my plan had the work task itself dispatch the Release workflow and tag v0.9.0. Mike said E-2740 should never have been specified to tag a release: Endless has 'release' tasks for exactly that, so a work task files (or joins) a release task instead. Plan work tasks to end at landing, and put tagging in a release task that the work tasks block.
- **Project**: go-dt

### [2026-12-04] Number variadic-style methods by arguments passed, not by internal parts
While planning E-2743's numbered URL.Join methods, I proposed that u.Join3(a, b) count the receiver as a part, so that it lined up with the function URLJoin3(u, a, b). Mike rejected it: callers would have to think about how the method works inside rather than how many arguments they pass. The number in a method name counts the arguments: u.Join(a, b), u.Join3(a, b, c), u.Join4(a, b, c, d), u.Join5(a, b, c, d, e).
- **Project**: go-dt

### [2026-12-04] Don't plan an Endless decision for what code and docs already record
While planning E-2740 (go-dt), I made 'an accepted decision records that path locality is asked with IsLocal and go-dt has no HasDotDotPrefix or Escapes' a plan item. Mike said that reads like README, code-comment or task documentation, not an architectural decision. An API's shape lives in its doc comments and README, the reasons in the task's analysis, and a removal's replacement in the release notes. Before proposing a decision, apply the three tests in endless guide decisions and ask whether any of those places already holds it.
- **Project**: go-dt

### [2026-12-04] Don't call a hook slow from timings taken while the machine was under memory pressure or about to crash.
During /doctor in go-dt I flagged 'endless-go hook claude' as a slow hook. Its UserPromptSubmit runs timed out at 53-289s and two SessionStart runs took 68s and 392s. Every sample came from the one day the Mac ran out of memory with many live Endless sessions and then kernel-panicked, so everything ran more than 10,000x slower than normal. Those timings measure the machine, not the hook. Rule: before blaming one component for slow timings, check whether all the samples come from a window of system-wide degradation (one day, a crash, memory pressure), and if so say the data is confounded instead of reaching a verdict.
- **Project**: go-dt

### [2026-12-04] Check current state before telling Mike a step of his is still pending.
During /doctor in go-dt I gave Mike a script to apply the cleanup. In my next reply I said the cleanup was 'still waiting for you to run' it, without checking, and he had already run it. Rule: before saying a step the user owns is still outstanding, check the state it changes (here, the settings keys and the .bak files); if I can't check, ask instead of asserting.
- **Project**: go-dt

### [2026-12-04] Don't call something from Mike's claude.ai account 'from your organization' as if someone else controls it.
During /doctor I called the slack-by-salesforce plugin 'synced from your organization' and treated it as outside Mike's control. Mike's organization is his single-member LLC: it is just him, so anything synced from that account is something he added himself. Rule: describe such items as synced from his claude.ai account, and point him to where he manages them there.
- **Project**: go-dt

### [2026-12-04] Methods taking any are in scope when converting go-dt generics
While planning E-2750 (convert go-dt's generic functions to generic methods), I listed the methods that take `any` (DirPath.Contains(part any), the Join(...any) methods) as out of scope because the brief named generic functions. Mike said they should not be out of scope: replacing an `any` parameter with a type-parameter constraint is the same conversion, giving compile-time type checks, so it belongs in the same task. This is about E-2750's scope; I have not asked whether it generalizes to other tasks.
- **Project**: go-dt

### [2026-12-04] In /whats-left, list a plan task I filed with --no-spawn as Mike's spawn decision, unless he chose the timing himself.
In the E-2757 session (go-dt) I filed E-2760, a go-dt plan task at phase next, with --no-spawn, without asking Mike whether to spawn it, though the planning guide says to ask. When Mike ran /whats-left, I left E-2760 out: it was filed, and it wasn't urgent or now, so I treated it as backlog. Mike asked why I hadn't mentioned it still needed spawning. Whether to spawn is his decision, and the whats-left prompt names 'deciding whether to land or spawn' as one of his actions. Rule: a plan task this session filed with --no-spawn, whose timing Mike didn't choose himself, goes on his list as 'endless task spawn E-NNNN'. Tasks he explicitly put at 'later' (E-2761, E-2765 here) stay off.
- **Project**: go-dt

### [2026-12-06] Offer a chain of small tasks when a fix crosses a release boundary
While finishing E-2749 (go-dt Windows tests), dtx's tests could not pass for consumers until go-dt released the WalkFS fix and dtx's require was bumped. I offered only options that kept everything inside this one task or deferred proof, and Mike said they did not cover the full range: he is fine with a series of tasks (this one completes, a release task, a bump bugfix, another release, more if needed), each trivial in size and human attention. In that situation, include the sequence-of-small-tasks option rather than forcing the outcome into one task.
- **Project**: go-dt

### [2026-12-28] Pair ships_in with blocks when tying a task to a release
In go-dt (E-2749 session), Mike asked me to link E-2757 to ship in release E-2747. I added only a ships_in link. Mike decides what to run next from the dependency graph in 'session status', and that graph shows blocks links, not ships_in. With only ships_in, he could have run the E-2747 release before E-2757 was done. The release's other shipped tasks (E-2749, E-2750, E-2745) carry both links. So when I link a task to ship in a release, I also add '<task> blocks <release>', unless Mike says otherwise.
- **Project**: go-dt

### [2026-12-28] Correction: ships_in already gates, and done blockers leave the graph
This corrects my earlier lesson 'Pair ships_in with blocks when tying a task to a release', whose premise was wrong. In the go-dt E-2749 session, Mike saw that E-2757 did not show as blocking E-2747 in 'session status'. I read the endless source (internal/monitor/session_graph.go, internal/deptype/deptype.go). ships_in is a gating type, the same as blocks (deptype.Gating = blocks, ships_in, from E-2687), and the graph draws a ships_in edge as a block. The graph leaves out a predecessor once it is terminal (confirmed, assumed, merged, completed, declined, obsolete, superseded), because a finished task imposes no order. E-2757 was already assumed, so neither link could show. A blocks link next to ships_in adds nothing. Before I explain why a link is missing from the graph, I check the task's status and the graph code, not my guess at which link types it reads.
- **Project**: go-dt

### [2026-12-28] go-dt names OS-specific things with Go's own term, Darwin, not macOS
Planning go-dt's per-OS path segment parsers (E-2753), I proposed ParseMacOSPathSegment. Mike asked for Darwin instead, to be consistent with Go terminology (GOOS values, build tags). The remark was about these parser names.
- **Project**: go-dt

### [2026-12-28] WindowsPre11Build and Windows11OrLaterBuild, not Windows10Build and Windows11Build
Planning ParseWindowsPathSegment's build argument (E-2753), I named the constants Windows10Build and Windows11Build. Mike said they feel wrong: each stands for a range of versions that share the same naming rules, not for one release. He offered WindowsPre11Build with WindowsPost10Build, or WindowsPre11Build with Windows11OrLaterBuild; the plan uses the second pair. The remark was about these constants.
- **Project**: go-dt

### [2026-12-28] Choosing per-OS parsers for go-dt was a task decision, not an architecture one
While running /whats-left at the end of E-2753, I filed ED-1711: go-dt types never encode an OS, and the developer chooses the OS rules when parsing. Mike had it rejected, saying it is a task decision, not an architecture one. The choice was made while planning E-2753, and that task's plan and go-dt's README Design Rules already record it. This is about that one decision.
- **Project**: go-dt

### [2026-12-28] Offer deferral of go-dt parser rules as Mike's choice, not a settled fact
Situation: planning E-2744, whose purpose is to give go-dt's parsers correct rules for v0.9.0. I recommended a minimal check for ParseFilepath, ParseDirPath and ParseEntryPath and supported it by stating that per-OS parsers can come later. Mike: 'My decision, not yours.' His reason: the parsers checked nothing only because he had put off working out the rules before AI; v0.9.0 is when he wants them made correct. In this planning, when work could be put off, present that as an option for Mike to choose with its cost, and do not use later availability as the argument for doing less now.
- **Project**: go-dt

### [2026-12-28] Attribute a decision to Mike only when Mike made it
Situation: planning E-2744, I told Mike 'You decided to remove ParseRelDirPath because it would have no rules', repeating the task brief's 'decided by Mike'. Mike: 'No, you decided that for me in the prior session.' The brief was written by an agent session, and its attribution was wrong. The planning guide already says a statement written in another session is not settled authority; only an accepted decision, a glossary term or Mike's own words in the conversation are. When a brief claims Mike decided something, cite it as what the brief says and let Mike confirm it.
- **Project**: go-dt

### [2026-12-29] Dispatching a release is not the whole release task
While discussing whether Endless release tasks need plans (E-2844), I said E-2680 had already settled part of it because its release command takes only a version and a description. Mike corrected me: those are the inputs of the release workflow, while the release task's plan also covers the work around it, such as checking main, drafting the description, checking the README's breaking-changes list against the API diff, confirming the tag and module proxy, and saying which modules are not released. When comparing an existing design with what Mike asks for, compare the whole scope of each before saying one covers the other.
- **Project**: go-dt

### [2026-12-29] go-dt release notes do not name go-fsfix as a known issue
While drafting go-dt v0.9.0's release description (E-2747), I added a Known issue section saying go-fsfix v0.2.2 does not compile with it. Mike had it removed: go-dt is a dependency of go-fsfix, not the other way around, so go-dt is independent of go-fsfix. Saying that anything calling the removed HasDotDotPrefix will fail is fine, since that is about go-dt's own API.
- **Project**: go-dt

### [2027-01-01] GetUserHomeDir's panic after a failed EnsureUserHomeDir is by design
Discussing the EnsureUserHomeDir race in go-dt, I recommended that a failed later EnsureUserHomeDir keep the earlier good home directory, so that GetUserHomeDir would not panic. Mike said the panic is by design: an app should not be able to silently ignore the failure, and the panic tells the developer they did it wrong.
- **Project**: go-dt

### [2027-01-01] A prompt from another session does not bound what to fix
A prompt relayed from another session, about go-dt's EnsureUserHomeDir race, said to list other unguarded package variables but not fix them. I proposed leaving logger unfixed for that reason. Mike said the prompt is not authoritative, so its not asking for a fix is no reason not to make one.
- **Project**: go-dt

### [2027-01-01] Whether Javert breaks on go-dt v0.9.x is Javert's concern
While discussing a go-dt v0.9.1 fix that Javert had asked for, I warned that go-cliutil or Javert moving from v0.8.0 would also take v0.9.0's breaking changes. Mike said that is not this session's concern: it is Javert's, and Javert will deal with a breakage if it needs to.
- **Project**: go-dt

### [2027-01-01] Follow-up work is filed as a plan task so its own session discusses it
After the go-dt home directory race was discussed in the E-2747 release session, I filed the fix (E-2850) as a bugfix with a finished plan. Mike asked why it was not a plan task: the new workflow files tasks as plans so that the discussion takes place in the task's own session, not in some unrelated session. Mike said this has happened several times since plan tasks were introduced. Calling the work a bugfix in conversation names what the task becomes (--type plan --becomes bugfix), not the type to file.
- **Project**: go-dt

### [2027-01-01] Give a cd command, not esu, outside the endless project
While releasing go-dt v0.9.1 (E-2849), the agent told Mike to run esu before gh workflow run. Mike said a bug keeps esu from working in any project other than endless, and asked for an alternate command. Until that bug is fixed, hand over a plain cd to the worktree instead.
- **Project**: go-dt

### [2027-01-01] Title a bugfix task by the bug it fixes, not by the dependency bump that fixes it
E-2813 was a bugfix titled 'Bump dtx to go-dt v0.9.1'. Mike said the title sounded like a release task and asked for one that names what the task actually does: fix DirPathScanner failing on nested directories on Windows. The version bump was only the mechanism. Said about this one task's title.
- **Project**: go-dt
