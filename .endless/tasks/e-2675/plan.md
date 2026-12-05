# Rename go-dt's Parse*Args types to drop the Parse prefix

Rename go-dt's eight `Parse*Args` types by removing only the `Parse` prefix:

| Old name | New name |
|---|---|
| `ParseEmailAddressArgs` | `EmailAddressArgs` |
| `ParseGitObjectIDArgs` | `GitObjectIDArgs` |
| `ParseGitShortObjectIDArgs` | `GitShortObjectIDArgs` |
| `ParseHostnameArgs` | `HostnameArgs` |
| `ParseInternetDomainArgs` | `InternetDomainArgs` |
| `ParseMailboxArgs` | `MailboxArgs` |
| `ParseVersionArgs` | `VersionArgs` |
| `ParseVersionLabelArgs` | `VersionLabelArgs` |

This is a clean break: the old names are removed, and no alias stays behind.

## Approach

1. Rename each type at its declaration (`email_address.go`, `git_object_id.go`,
   `hostname.go`, `internet_domain.go`, `mailbox.go`, `version.go`,
   `version_label.go`), and update every use in go-dt's root package. That
   includes `mailbox.go`'s copy into `EmailAddressArgs` and
   `EmailAddress.Validate`.
2. Update every comment that names an old type: the types' doc comments, the
   Parse functions' doc comments, the comment in `errors.go` that names
   `InternetDomainArgs.RejectedSuffixes`, and the commented-out
   `MakeEmailAddress` signature in `email_address.go`.
3. Update the callers in the `test/` module (`hostname_test.go`,
   `internet_domain_test.go`, `git_types_test.go`, `email_address_test.go`,
   `version_test.go`, `mailbox_test.go`) and in `examples/hook_adapters/main.go`.
4. Update the README's four references.
5. Run `just ensure-valid` (tidy, test, lint, vet, examples) and check that
   no `Parse…Args` identifier remains outside `.endless/`.

Fields, Parse function names, signatures other than the type name, and parse
behavior stay the same. No other go-pkgs module uses these types, so no
dependent module needs a change. Historical task records under
`.endless/tasks/` keep the old names because they record what was true then.
