package launcher

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labnet"
)

// StartTimeout is how long an engine is given from its start until it listens. A variable for a test to shorten.
var StartTimeout = 60 * time.Second

// An Instance is an engine a run started: where it listens, on the loopback, and the directory it keeps its data in.
type Instance struct {
	Engine Engine
	Addr   string // 127.0.0.1:<port>, as a service is given it
	Dir    string // its data directory, in the run's directory
	proc   *Process
}

// Process is the engine's.
func (i *Instance) Process() *Process {
	return i.proc
}

// startEngine starts an engine from its executable, on a free port of the loopback, on a fresh directory of its own
// in dir. MySQL is first told to initialize that directory, with an empty password for its root account: the account
// exists for minutes, on the loopback. Every listener of the engine is on 127.0.0.1: MySQL's X plugin is switched
// off, since with it on mysqld opens a second listener on every interface, and neither engine is given a socket or a
// pid file outside its directory. An engine that ends before it listens, or that does not listen in StartTimeout, is
// stopped and named, with the last of what it wrote.
func startEngine(ctx context.Context, r Release, bin string, dir string, out io.Writer) (*Instance, error) {
	port, err := FreePort()
	if err != nil {
		return nil, err
	}
	data := filepath.Join(dir, string(r.Engine))
	if err := os.MkdirAll(data, 0o700); err != nil {
		return nil, err
	}
	var args []string
	switch r.Engine {
	case MongoDB:
		args = []string{"--dbpath", data, "--bind_ip", labconfig.Loopback, "--port", strconv.Itoa(port), "--nounixsocket"}
	case MySQL:
		if err := initialize(bin, data, out); err != nil {
			return nil, err
		}
		args = []string{
			"--no-defaults", "--datadir=" + data, "--bind-address=" + labconfig.Loopback, "--port=" + strconv.Itoa(port),
			"--socket=" + filepath.Join(data, "mysql.sock"), "--pid-file=" + filepath.Join(data, "mysqld.pid"),
			"--mysqlx=OFF", "--skip-log-bin",
		}
	default:
		return nil, fmt.Errorf("launcher: %q is not one of the lab's engines", r.Engine)
	}
	proc, err := start(ctx, string(r.Engine), bin, args, nil, out)
	if err != nil {
		return nil, err
	}
	i := &Instance{Engine: r.Engine, Addr: net.JoinHostPort(labconfig.Loopback, strconv.Itoa(port)), Dir: data, proc: proc}
	if err := i.listen(ctx); err != nil {
		grace, cancel := context.WithTimeout(ctx, StartTimeout/4)
		notEnded := proc.Stop(grace)
		cancel()
		return nil, errors.Join(err, notEnded)
	}
	return i, nil
}

// initialize is `mysqld --initialize-insecure` into a fresh data directory.
func initialize(bin, data string, out io.Writer) error {
	kept := &tail{out: out}
	cmd := exec.Command(bin, "--no-defaults", "--initialize-insecure", "--datadir="+data)
	cmd.Stdout, cmd.Stderr = kept, kept
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("launcher: mysql did not initialize its directory: %w; it wrote:\n%s", err, kept.String())
	}
	return nil
}

// listen waits until the engine accepts a connection on its address, until it ends, or until ctx is done. The
// connection is made with the lab's dialer, as every dial is, and reaches that one address.
func (i *Instance) listen(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, StartTimeout)
	defer cancel()
	origin, err := labnet.OriginsOf(i.Addr)
	if err != nil {
		return err
	}
	dialer := labnet.NewRecorder().Dialer(origin...)
	for {
		conn, err := dialer.DialContext(ctx, "tcp", i.Addr)
		if err == nil {
			return conn.Close()
		}
		if ended, how := i.proc.Exited(); ended {
			return fmt.Errorf("launcher: %s ended before it listened on %s: %v; its last output:\n%s", i.Engine, i.Addr, how, i.proc.Tail())
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("launcher: %s did not listen on %s: %v; its last output:\n%s", i.Engine, i.Addr, ctx.Err(), i.proc.Tail())
		case <-time.After(100 * time.Millisecond):
		}
	}
}

// FreePort is a port nothing holds on the loopback: a listener is opened on 127.0.0.1:0 to learn it and closed at
// once, for an engine, or a service under test, to open its own listener on it.
func FreePort() (int, error) {
	listener, err := net.Listen("tcp", net.JoinHostPort(labconfig.Loopback, "0"))
	if err != nil {
		return 0, fmt.Errorf("launcher: no free port on the loopback: %w", err)
	}
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port
	return port, nil
}
