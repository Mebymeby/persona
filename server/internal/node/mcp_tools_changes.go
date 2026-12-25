package node

import (
	"context"
	"encoding/json"

	"github.com/nwverse/persona/server/internal/assistantwire"
	"github.com/nwverse/persona/server/internal/node/localext"
)

func mcpToolsParams(input json.RawMessage, session string, assistant, guest bool) assistantwire.MCPToolsQuery {
	return localext.Query(input, session, assistant, guest)
}

// Read the launch snapshot under the same lock as runner handover.
func (p *assistantProc) startupCatalog() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.catalogDigest
}

func (n *Node) staleCatalog(ctx context.Context, p *assistantProc, idleSend bool) bool {
	return localext.Stale(ctx, n.discoverMCP, n.guestMCPSessionID(p.id), p.cwd, p.toolSet, p.guest, idleSend, p.startupCatalog)
}

// Every launch, including retries and cold compactions, starts with a fresh snapshot.
// No predecessor still owns the session when the launch path reaches this point.
func (n *Node) launchCatalog(ctx context.Context, id, cwd, set string, guest, claudePrewarm bool) string {
	return localext.ProbePrepareAndWarm(ctx, &n.toolVisibility, n.discoverMCP, n.guestMCPSessionID(id), id, cwd, set, guest, func() {
		if claudePrewarm && !guest {
			n.prewarmMCPDiscovery(id, true, localext.ClaudePrewarmQuery(id, cwd, set))
		}
	})
}

// keepUnpersistedTraexCatalog preserves a live traex assistant process whose rollout
// file has not yet been written on disk (traex only persists its rollout on turn 1, so
// stopping it before turn 1 causes thread/resume to fail with -32600). It refreshes the
// process's catalog snapshot in place instead of forcing a restart.
func (n *Node) keepUnpersistedTraexCatalog(ctx context.Context, p *assistantProc, id string) bool {
	if p == nil || p.agent != traexAgent || !p.alive() || n.traexPath(id) != "" {
		return false
	}
	if digest := n.launchCatalog(ctx, p.id, p.cwd, p.toolSet, p.guest, false); digest != "" {
		p.mu.Lock()
		p.catalogDigest = digest
		p.mu.Unlock()
	}
	return true
}
