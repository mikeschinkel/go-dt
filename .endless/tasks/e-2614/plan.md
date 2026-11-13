# Approach

Add an `ErrKV() ErrKV` method to each of the seven git types in go-dt's root package, in the file that defines the type (git_ref.go, git_branch_name.go, git_tag_name.go, git_remote_name.go, git_revision.go, git_object_id.go for both object ID types). Each follows the existing one-liner form, `return kv{k: "<key>", v: <receiver>}`, with a doc comment in the Mailbox/EmailAddress style: "ErrKV returns r as error metadata under the key "git_ref"."

Keys are the type name in snake case: git_ref, git_branch_name, git_tag_name, git_remote_name, git_revision, git_object_id, git_short_object_id.

Nothing else changes: Parse and Validate keep reporting the rejected text under "input", since at that point the value is not yet a valid instance of the type.

Tests go in the existing go-dt test/ module file git_types_test.go: one table over the seven types asserting each ErrKV's key and that its value is the receiver, read back through the ErrKV interface.
