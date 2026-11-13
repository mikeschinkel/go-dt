The question for this task is whether go-dt should have a type for the short form of a remote-tracking branch, `origin/main`, or should instead say in the README that the full ref `refs/remotes/<remote>/<branch>` as a GitRef is how go-dt represents it. The reasoning below was worked out in a chat on 2026-11-13 and is a starting point, not a decision.

The case against a type: the short form cannot be split into remote and branch by string rules alone. `a/b/c` is remote `a` with branch `b/c` or remote `a/b` with branch `c`, and only the repository's remote list decides. A type that cannot inspect its own parts earns little over a string, and a type that pretends to split it would be wrong. A program that needs the parts can ask git for `branch.<name>.remote` (a GitRemoteName) and `branch.<name>.merge` (a GitRef under `refs/heads/`, so ToBranchName gives the GitBranchName), and neither needs a split. The go-gitutil task that adopts the git types plans to replace its split of the short form with those lookups.

The case for a type: `origin/main` is a form git prints (`git branch -r`, `git rev-parse --abbrev-ref @{upstream}`) and that every git user meets, so a go-dt type gives it a name, a Parse function and validation (a refname path with at least one `/`), and a ToRef to `refs/remotes/<value>`. Even without a split it stops a remote-tracking name being passed where a GitBranchName is meant, which a plain string or a GitRevision does not.

Candidate names, with the Name suffix marking the short form as it does for GitBranchName, GitTagName and GitRemoteName:

- GitRemoteTrackingBranchName: git's glossary term. ToRef would give `refs/remotes/<value>` and GitRef would gain ToRemoteTrackingBranchName. Preferred if a type is added.
- GitRemoteBranchName: shorter, but reads as the branch as it exists on the remote (`main` on origin), a different thing.
- GitUpstreamBranch or GitUpstream: matches `@{upstream}` and `--set-upstream-to`, but upstream is a relationship, and `branch.<name>.remote` can be `.`, so the value is not always in the joined form.
- GitTrackingBranchName: older git documentation uses "tracking branch" for the local branch that does the tracking, so it points the wrong way.

Whichever way it goes, the README's "Git Types" section should state the outcome after the table and before the conversion rules: either the new type's row and conversions, or a paragraph saying the full GitRef is the representation and why.
