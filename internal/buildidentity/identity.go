package buildidentity

import (
	"fmt"
	"sync"
)

const (
	releaseVersion = "2.6.4-alpha.1"
	buildTimeUTC = "2026-11-11T01:50:52Z"
	sourceRevision = "3a37b0251804e440c7138b5169633e1a2fde1e1c"
	sourceDirty = 0
)

var logged sync.Map

func Line(product string) (string, bool) {
	if _, loaded := logged.LoadOrStore(product, struct{}{}); loaded {
		return "", false
	}
	return fmt.Sprintf("[build_identity] summary: component build identity; component=go product=%s release_version=%s build_time_utc=%s source_revision=%s source_dirty=%d", product, releaseVersion, buildTimeUTC, sourceRevision, sourceDirty), true
}

func Release(product string) {
	logged.Delete(product)
}
