package events

import "hop.top/kit/go/runtime/bus"

const (
	RepoAuditDone    bus.Topic = "rsx.repo.audit.done"
	RepoAuditPassed  bus.Topic = "rsx.repo.audit.passed"
	RepoAuditVetoed  bus.Topic = "rsx.repo.audit.vetoed"
	RepoCacheCleared bus.Topic = "rsx.repo.cache.cleared"
)
