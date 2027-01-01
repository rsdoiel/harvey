package harvey

// The workspace's exit codes that harvey gives so far (CODING.md).
const (
	exitOK           = 0
	exitUsage        = 2
	exitData         = 65
	exitNoInput      = 66
	exitUnavailable  = 69
	exitIO           = 74
	exitTempFail     = 75 // interrupted: the table has no code of its own for it
	exitNoPermission = 77
	exitConfig       = 78
)
