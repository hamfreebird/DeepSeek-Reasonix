package attach

import (
	"context"
	"errors"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"reasonix/internal/contract/config"
	"reasonix/internal/platform/remote/sftpfs"
)

// browseLinger keeps a connection the picker opened alive past its answer.
// Stepping into a folder is a second call, and a link dropped between the two
// re-dials — which on a passphrase-protected key means asking for it again.
const browseLinger = 45 * time.Second

// browseCap bounds one answer. A home directory on a shared box holds tens of
// thousands of entries, and a picker showing the first few hundred with a note
// is the one that stays usable; silently cutting it would read as "that folder
// is not there".
const browseCap = 500

// Listing is one directory on the far machine, in that machine's own spelling.
// Parent is carried rather than cut from Path: neither side's path rules
// describe the other's, and a Windows host answers a mac with a drive letter.
type Listing struct {
	Path      string
	Parent    string
	Folders   []Folder
	Truncated bool
	// Unlisted: the folder exists and is a directory, but the machine would not
	// list what is inside. It can still be chosen.
	Unlisted bool
}

// Folder is one directory inside a Listing. The name comes from the machine
// that owns it for the same reason the parent does.
type Folder struct {
	Name string
	Path string
}

// Browse lists the directories under dir on host, resolving an empty dir to the
// login home. It holds the connection and nothing above it: no reasonix is
// installed and no serve is started, so choosing a folder costs one dial even
// on a machine this build has never run on.
func (p *Pool) Browse(ctx context.Context, host, dir string) (Listing, error) {
	host = strings.TrimSpace(host)
	if host == "" {
		return Listing{}, errors.New("attach: no host named")
	}
	// A kernel this machine already runs has its folders here, not behind SSH:
	// the picker asks one question and a local entry answers it locally.
	if entry, ok := localHost(host); ok {
		return localBrowse(entry, dir)
	}
	l, dialer := p.holdLink(host)
	if dialer {
		p.dial(l, Call{})
	}
	if err := l.wait(ctx); err != nil {
		p.dropLink(l)
		return Listing{}, err
	}
	// Released on a timer, not at return — see browseLinger.
	defer func() { time.AfterFunc(browseLinger, func() { p.dropLink(l) }) }()

	if strings.TrimSpace(dir) == "" {
		dir = "~"
	}
	at, entries, err := l.client.Dirs(ctx, dir)
	if errors.Is(err, sftpfs.ErrNotListable) {
		out := listingOf(at, nil)
		out.Unlisted = true
		return out, nil
	}
	if err != nil {
		return Listing{}, err
	}
	return listingOf(at, entries), nil
}

func listingOf(at string, entries []sftpfs.Entry) Listing {
	out := Listing{Path: at}
	if up := path.Dir(at); up != at {
		out.Parent = up
	}
	for _, e := range entries {
		if e.IsDir {
			out.Folders = append(out.Folders, Folder{Name: e.Name, Path: e.Path})
		}
	}
	// SFTP answers in whatever order the far filesystem holds them.
	slices.SortFunc(out.Folders, func(a, b Folder) int { return strings.Compare(a.Name, b.Name) })
	if len(out.Folders) > browseCap {
		out.Folders, out.Truncated = out.Folders[:browseCap], true
	}
	return out
}

// localBrowse lists one directory on this machine for a kernel it already runs.
// The far picker and this one ask the same question, so a local entry answers
// here instead of being handed to SSH. Its starting folder is the one the entry
// names — the input this build can state without reading this process's.
func localBrowse(entry config.RemoteHostEntry, dir string) (Listing, error) {
	at := strings.TrimSpace(dir)
	if at == "" || at == "~" {
		at = strings.TrimSpace(entry.DefaultWorkspace())
	}
	if at == "" {
		return Listing{}, errors.New("attach: this local entry names no folder to start from")
	}
	abs, err := filepath.Abs(at)
	if err != nil {
		return Listing{}, err
	}
	entries, err := os.ReadDir(abs)
	if err != nil {
		return Listing{}, err
	}
	out := Listing{Path: abs}
	if up := filepath.Dir(abs); up != abs {
		out.Parent = up
	}
	for _, e := range entries {
		if e.IsDir() {
			out.Folders = append(out.Folders, Folder{Name: e.Name(), Path: filepath.Join(abs, e.Name())})
		}
	}
	slices.SortFunc(out.Folders, func(a, b Folder) int { return strings.Compare(a.Name, b.Name) })
	if len(out.Folders) > browseCap {
		out.Folders, out.Truncated = out.Folders[:browseCap], true
	}
	return out, nil
}
