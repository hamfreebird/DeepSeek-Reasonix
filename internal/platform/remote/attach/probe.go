package attach

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"time"

	"reasonix/internal/contract/config"
	"reasonix/internal/platform/remote/bootstrap"
)

// Probe reads what a first connect to host would depend on. Like Browse it
// holds the connection and nothing above it — nothing is installed and no
// serve is started — so a machine this build has never reached can still say
// what it is missing, which is exactly when a reader needs to know.
func (p *Pool) Probe(ctx context.Context, host string) (bootstrap.Report, error) {
	host = strings.TrimSpace(host)
	if host == "" {
		return bootstrap.Report{}, errors.New("attach: no host named")
	}
	// A kernel this machine already runs needs no dial and installs nothing;
	// asking SSH about it would report the only route a local entry forbids.
	if entry, ok := localHost(host); ok {
		return localReport(entry), nil
	}
	l, dialer := p.holdLink(host)
	if dialer {
		p.dial(l, Call{})
	}
	if err := l.wait(ctx); err != nil {
		p.dropLink(l)
		return bootstrap.Report{}, err
	}
	// Released on a timer, the way the picker's is: a probe is usually the
	// thing done just before connecting, and re-dialing in between would ask
	// for a passphrase twice.
	defer func() { time.AfterFunc(browseLinger, func() { p.dropLink(l) }) }()

	install := p.opts.Install
	if install == "" {
		install = l.install
	}
	// The same options serve would install under. A probe reporting a route
	// that attach would not take is worse than no probe.
	return bootstrap.Probe(ctx, l.client, bootstrap.Options{
		Install:        install,
		LocalBinary:    p.opts.LocalBinary,
		LocalGOOS:      runtime.GOOS,
		LocalGOARCH:    runtime.GOARCH,
		ProductVersion: p.opts.Version,
		FetchBinary:    p.opts.FetchBinary,
		MinVersion:     bootstrap.PaneFloor(p.brokers(l)),
	})
}

// localReport answers for a kernel this machine already runs: the routes a
// machine over there would be asked about do not exist, and the one that does
// is the loopback address its entry already carries. Its home is the folder the
// entry names, which is the only start this build can state without reading
// this process's.
func localReport(entry config.RemoteHostEntry) bootstrap.Report {
	return bootstrap.Report{
		OS:     runtime.GOOS,
		Arch:   runtime.GOARCH,
		Home:   entry.DefaultWorkspace(),
		Routes: []bootstrap.Route{{Name: "local"}},
	}
}
