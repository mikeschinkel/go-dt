Only DirPath, Filepath and EntryPath have ErrKV() methods that call ToTilde(); the other ErrKV() methods hold no paths.

ToTilde() calls GetUserHomeDir(), which panics on purpose when the program never called EnsureUserHomeDir(). That panic stays: it tells a program that uses the ~ API that it skipped the setup call. The problem is only that ErrKV() sits on the error path, and error-handling code should take special effort not to generate errors itself. Storing the full path removes the home-directory lookup from the error path entirely, instead of hiding the panic.

Storing the value in its own type (DirPath rather than TildeDirPath) also lets callers read it back with ErrValue[dt.DirPath], which matches the type the method belongs to.

Replacing $HOME with ~ is a display concern. Per Mike, it does not belong in doterr (entry.Error()), and if it is ever wanted it belongs in go-cliutil's error printing. Nobody has yet recognized full paths in printed errors as a problem, so this task does not add it.

Rejected: making GetUserHomeDir() look up the home directory itself on first use. That silences the deliberate panic for every caller of the ~ API, not just the error path.
