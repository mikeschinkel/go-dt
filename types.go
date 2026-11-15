package dt

type (
	// Filename with name and extension, if exists, but no path component

	// FileExt is a filename extension with leading period ('.')
	FileExt string

	// Identifier has a letter or underscore, then letters, digits, or underscores.

	// VolumeName returns the name of the mounted volume on Windows. It might be
	// "C:" or "\\server\share". On other platforms it is always an empty string.
	VolumeName string

	// TimeFormat controls how timestamps are rendered: e.g. "2006-01-02".
	TimeFormat string
)
