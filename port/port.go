//spellchecker:words port
package port

//spellchecker:words context errors time
import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"go.tkw01536.de/pkglib/errorsx"
)

var (
	errFreePortRange = errors.New("free port is not positive")
	errFindFreePort  = errors.New("failed to find free port")
	errCloseListener = errors.New("failed to close listener")
)

// FindFreePort picks a random (positive) unassigned port on the given hostname.
//
// It is assumed that tcpHostname only contains a hostname, such as an ip address or a locally resolvable name, and in particular that it does not contain a port.
//
// It is only guaranteed that the selected port is free at the time the function is invoked, and other programs may race to claim it after the function returns.
// A caller that wishes to immediately use the selected port should use [UseFreePort] instead.
// If no free port is found, or ctx expires, an error is returned.
func FindFreePort(ctx context.Context, tcpHostname string) (int, error) {
	l, port, err := UseFreePort(ctx, tcpHostname)
	if err != nil {
		return 0, err
	}
	if err := l.Close(); err != nil {
		return 0, fmt.Errorf("%w: %w", errCloseListener, err)
	}
	return port, nil
}

// UseFreePort is like [FindFreePort] except that it returns a [net.Listener] on the selected port.
// Unlike [FindFreePort] it therefore does not race with other programs.
//
// It is also guaranteed that the listener is valid if and only if err != nil.
func UseFreePort(ctx context.Context, tcpHostname string) (net.Listener, int, error) {
	var lc net.ListenConfig

	l, err := lc.Listen(ctx, "tcp", net.JoinHostPort(tcpHostname, "0"))
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %w", errFindFreePort, err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	if port <= 0 {
		closeErr := l.Close()
		return nil, 0, errorsx.Combine(closeErr, errFreePortRange)
	}
	return l, port, nil
}

const DefaultWaitPortInterval = 10 * time.Millisecond

// WaitForPort repeatedly attempts to connect to the given tcp address until a connection succeeds.
// Once the connection succeeds, it is immediately closed.
//
// interval determines the duration between connection attempts, if zero [DefaultWaitPortInterval] is used.
//
// If the context closes before a connection is successful, returns an error wrapping the context error.
func WaitForPort(ctx context.Context, addr string, interval time.Duration) error {
	var dialer net.Dialer

	if interval <= 0 {
		interval = DefaultWaitPortInterval
	}

	timer := time.NewTimer(interval)
	for {
		var conn net.Conn
		var err error

		// try to connect with the given timeout
		conn, err = dialer.DialContext(ctx, "tcp", addr)

		// if we connected close the connection again
		if err == nil {
			if err := conn.Close(); err != nil {
				return fmt.Errorf("failed to close connection: %w", err)
			}
			return nil
		}

		// wait to try again, or close if the context is done.
		timer.Reset(interval)
		select {
		case <-ctx.Done():
			return fmt.Errorf("context cancelled: %w", ctx.Err())
		case <-timer.C:
		}
	}
}
