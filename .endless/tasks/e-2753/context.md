## Found while planning the Windows test task (E-2749)
`dtx.ParseWindowsPathSegment` has no `goto end` after its trailing-space and trailing-period checks. It sets the error and goes on, so it returns a non-empty segment together with the error, and a segment ending in both a space and a period reports only the period error because the second assignment overwrites the first.
