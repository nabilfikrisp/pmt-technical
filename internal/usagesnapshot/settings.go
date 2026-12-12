package usagesnapshot

import "time"

const (
	maxAttempts    = 3
	retryBaseDelay = time.Second
	retention      = 30 * 24 * time.Hour

	filenameLayout       = "usage_2006-01-02_150405_WIB.csv"
	windowFilenameLayout = "usage_window_2006-01-02_150405_WIB.csv"
	temporaryFilePattern = ".usage-*.tmp"
	snapshotDirMode      = 0o750
)

var wib = time.FixedZone("WIB", 7*60*60)
