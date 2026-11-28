package serve

import (
	"strings"
	"sync"
)

// resumePrompt is what a restarted iteration kernel says to the conversation it
// resumed. It names what changed — the process — and what did not — the task,
// and leaves the model free to stop when nothing is left: an idle pane resumed
// by someone else's switch must not invent work.
const resumePrompt = "Reasonix restarted and this conversation was resumed from disk. " +
	"If the task is still unfinished, re-read the todo list and the transcript tail, then continue from the next incomplete step. " +
	"If nothing is left, say so and stop."

// resumeGate grants one continuation turn per kernel launch. A gate of its own
// rather than a bool on the hub: it is a single permission spent once, and two
// panes racing to resume must not both get one.
type resumeGate struct {
	mu      sync.Mutex
	pending bool
}

func (g *resumeGate) claim() bool {
	if g == nil {
		return false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.pending {
		return false
	}
	g.pending = false
	return true
}

// continueResumedPane starts the continuation turn for the first pane this
// restarted kernel resumed. A pane with no transcript is a fresh conversation,
// not a resumed one, and gets nothing.
func (h *Hub) continueResumedPane(send func(string), sessionPath string) {
	if strings.TrimSpace(sessionPath) == "" {
		return
	}
	if !h.resume.claim() {
		return
	}
	send(resumePrompt)
}
