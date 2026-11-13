Where to write it: the "Git Types" section of the README, after the table and before the conversion rules, since that is where a reader looks for a type and finds none. A short paragraph in the GitRef doc comment can point at it. An ADR is more than this needs: the decision is an omission with a stated reason, not a design principle, and the README paragraph is where it will be read.

What to say:

- The short form `origin/main` has no type. Git's term for it is a remote-tracking branch; its full ref `refs/remotes/<remote>/<branch>` is a GitRef, and that is how go-dt represents it.
- Why: the short form cannot be split into remote and branch by string rules alone. `a/b/c` is remote `a` with branch `b/c` or remote `a/b` with branch `c`, and only the repository's remote list decides. A type that cannot inspect its own parts earns little over a string, and a type that pretends to split it would be wrong.
- What to do instead: a program that needs the parts asks git for `branch.<name>.remote` (a GitRemoteName) and `branch.<name>.merge` (a GitRef under `refs/heads/`, so ToBranchName gives the GitBranchName). Neither needs a split.
- If a type is ever needed, the candidate names considered and their trade-offs, so the question is not re-derived:
  - GitRemoteTrackingBranchName: git's glossary term; parallels GitBranchName, GitTagName and GitRemoteName, where the Name suffix marks the short form; ToRef would give `refs/remotes/<value>` and GitRef would gain ToRemoteTrackingBranchName. Preferred if one is added.
  - GitRemoteBranchName: shorter, but reads as the branch as it exists on the remote (`main` on origin), a different thing.
  - GitUpstreamBranch or GitUpstream: matches `@{upstream}` and `--set-upstream-to`, but upstream is a relationship, and `branch.<name>.remote` can be `.`, so the value is not always in the joined form.
  - GitTrackingBranchName: older git documentation uses "tracking branch" for the local branch that does the tracking, so it points the wrong way.
- Such a type could validate the string as a refname path with at least one `/` and offer ToRef, and nothing else.

Nothing in this task adds a type or changes code behavior. It is documentation only, in the README and at most a doc comment.
