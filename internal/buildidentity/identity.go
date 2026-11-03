package buildidentity

import (
	"fmt"
	"sync"
)

const (
	releaseVersion = "2.6.2"
	buildTimeUTC = "2026-11-03T08:13:05Z"
	sourceRevision = "34b6fdaf761b3bd407f0f5ecefacbf36906ab211"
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
