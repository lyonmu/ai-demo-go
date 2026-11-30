package project

import (
	"hash/maphash"
	"sync"
)

var workspaceGates [64]sync.Mutex
var workspaceGateSeed = maphash.MakeSeed()

// LockWorkspaceMutation coordinates project changes with short filesystem publications.
// An empty ID serializes mutations of the Kaguya user Skill directory.
func LockWorkspaceMutation(id string) func() {
	gate := &workspaceGates[maphash.String(workspaceGateSeed, id)%uint64(len(workspaceGates))]
	gate.Lock()
	return gate.Unlock
}
