package serve

import "testing"

// TestResumeGateSpendsOneContinuationTurn is the restart contract: a pane
// resumed on a kernel a supervisor restarted gets one continuation turn, a
// fresh pane gets none, and the permission is spent by the first one.
func TestResumeGateSpendsOneContinuationTurn(t *testing.T) {
	var sent []string
	send := func(text string) { sent = append(sent, text) }
	h := NewHub(HubOptions{Resume: true})

	h.continueResumedPane(send, "")
	if len(sent) != 0 {
		t.Fatalf("a fresh pane got %d continuation turn(s), want none", len(sent))
	}
	h.continueResumedPane(send, "/sessions/s.jsonl")
	if len(sent) != 1 || sent[0] != resumePrompt {
		t.Fatalf("resumed pane got %q, want one resume turn", sent)
	}
	h.continueResumedPane(send, "/sessions/other.jsonl")
	if len(sent) != 1 {
		t.Fatalf("a second resumable pane got %d turns, want one per launch", len(sent))
	}
}

// TestOpenedKernelGetsNoContinuation holds the other half: a kernel a person
// opened owes nobody a turn, however the pane was resumed.
func TestOpenedKernelGetsNoContinuation(t *testing.T) {
	var sent []string
	h := NewHub(HubOptions{})
	h.continueResumedPane(func(text string) { sent = append(sent, text) }, "/sessions/s.jsonl")
	if len(sent) != 0 {
		t.Fatalf("opened kernel sent %q, want none", sent)
	}
}
