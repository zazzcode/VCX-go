package labtest

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/zazzcode/VCX-go/internal/labconfig"
	"github.com/zazzcode/VCX-go/internal/labtls"
	"github.com/zazzcode/VCX-go/internal/launcher"
	"google.golang.org/grpc/health/grpc_health_v1"
)

// engineVar is the stand-in's setting that names the engine's address it was given: the stand-in's own, written here.
const engineVar = "STANDIN_ENGINE"

// standIn is the stand-in, started under the name of accounts and given the engine named, when there is one.
func standIn(engine launcher.Engine) Service {
	return Service{
		Name: labtls.Accounts, Dir: "internal/labtest", Main: "./standin", Engine: engine,
		Settings: func(addr string) labconfig.Values { return labconfig.Values{engineVar: addr} },
	}
}

// TestTheHarnessStartsAServiceWithItsEngineAndStopsIt starts the stand-in as a service's tests start the service,
// with each real engine: built from its module, on a port of its own on the loopback, given the address of its engine.
// The service answers grpc.health.v1 over mutual TLS while its engine listens, and the close leaves no process and no
// directory. An engine that cannot be had skips its case, and says why.
func TestTheHarnessStartsAServiceWithItsEngineAndStopsIt(t *testing.T) {
	for _, engine := range launcher.Engines() {
		t.Run(string(engine), func(t *testing.T) {
			if !toBeHad(t, engine) {
				return
			}
			before := dirs(t)
			h, err := Start(t.Context(), standIn(engine), Options{})
			if err != nil {
				t.Fatalf("Start: %v", err)
			}
			t.Cleanup(func() {
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()
				if err := h.Close(ctx); err != nil {
					t.Errorf("the test's end closed the harness and got %v", err)
				}
			})

			host, port, err := net.SplitHostPort(h.Addr())
			if err != nil || host != labconfig.Loopback || port == "3101" {
				t.Errorf("the service listens on %q, not on the loopback and at a port of its own", h.Addr())
			}
			if !alive(h.Pid()) {
				t.Fatalf("the service, pid %d, is not running", h.Pid())
			}
			// A socket of MySQL's is named under the harness's directory, and a socket's path is short.
			if len(filepath.Join(h.dir, "mysql", "mysql.sock")) > 104 {
				t.Errorf("the harness's directory %s is too long for a socket's path", h.dir)
			}
			probe, err := h.connect(labtls.Launcher)
			if err != nil {
				t.Fatal(err)
			}
			defer probe.Close()
			answer, err := grpc_health_v1.NewHealthClient(probe).Check(t.Context(), &grpc_health_v1.HealthCheckRequest{})
			if err != nil || answer.Status != grpc_health_v1.HealthCheckResponse_SERVING {
				t.Errorf("the service does not answer the launcher's probe with SERVING: %v, %v", answer, err)
			}
			if !listens(t, h.Engine()) {
				t.Errorf("the engine does not listen on %s while the service runs", h.Engine())
			}
			if host, _, _ := net.SplitHostPort(h.Engine()); host != labconfig.Loopback {
				t.Errorf("the engine listens on %s, not on the loopback", h.Engine())
			}
			for _, made := range []string{string(engine), "service"} {
				if _, err := os.Stat(filepath.Join(h.dir, made)); err != nil {
					t.Errorf("the harness's directory does not hold %s: %v", made, err)
				}
			}

			pid, engineAddr, dir := h.Pid(), h.Engine(), h.dir
			if err := h.Close(t.Context()); err != nil {
				t.Fatalf("Close: %v", err)
			}
			if alive(pid) {
				t.Errorf("the service, pid %d, is running after the close", pid)
			}
			if listens(t, engineAddr) {
				t.Errorf("the engine still listens on %s after the close", engineAddr)
			}
			if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("the harness's directory %s is there after the close", dir)
			}
			if have := dirs(t); strings.Join(have, "\n") != strings.Join(before, "\n") {
				t.Errorf("after the close the temporary directory holds %q, and held %q before", have, before)
			}
		})
	}
}

// TestAServiceThatEndsAtItsStartIsNamedWithItsLastWordsAndNothingIsLeft: a service that refuses its settings and ends
// is not waited for until the timeout; the start fails naming the service and what it wrote last, and no process and
// no directory is left.
func TestAServiceThatEndsAtItsStartIsNamedWithItsLastWordsAndNothingIsLeft(t *testing.T) {
	before := dirs(t)
	service := standIn("")
	service.Settings = func(string) labconfig.Values { return labconfig.Values{engineVar: "nowhere"} }
	began := time.Now()
	h, err := Start(t.Context(), service, Options{})
	if err == nil || h != nil {
		t.Fatalf("Start answered %v and %v for a service that ends at its start", h, err)
	}
	for _, want := range []string{"accounts", "ended before it served", engineVar, "nowhere"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error does not name %q:\n%v", want, err)
		}
	}
	if took := time.Since(began); took > 20*time.Second {
		t.Errorf("the start took %s to name a service that had ended", took)
	}
	if have := dirs(t); strings.Join(have, "\n") != strings.Join(before, "\n") {
		t.Errorf("after the failed start the temporary directory holds %q, and held %q before", have, before)
	}
}

// TestAServiceThatCannotBeBuiltIsNamedAndNothingIsLeft: the error names the package that is not there, the build's
// own words, and that the build was made alone, with GOWORK=off.
func TestAServiceThatCannotBeBuiltIsNamedAndNothingIsLeft(t *testing.T) {
	before := dirs(t)
	service := standIn("")
	service.Main = "./nowhere"
	h, err := Start(t.Context(), service, Options{})
	if err == nil || h != nil {
		t.Fatalf("Start answered %v and %v for a package that is not there", h, err)
	}
	for _, want := range []string{"./nowhere", "GOWORK=off", "directory not found"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error does not name %q:\n%v", want, err)
		}
	}
	if have := dirs(t); strings.Join(have, "\n") != strings.Join(before, "\n") {
		t.Errorf("after the failed start the temporary directory holds %q, and held %q before", have, before)
	}
}

// TestAServiceWhosePortIsNotOneIsRefusedBeforeItStarts: the port is read by labconfig, which names what is wrong.
func TestAServiceWhosePortIsNotOneIsRefusedBeforeItStarts(t *testing.T) {
	before := dirs(t)
	service := standIn("")
	service.Settings = func(string) labconfig.Values { return labconfig.Values{"ACCOUNTS_PORT": "0"} }
	h, err := Start(t.Context(), service, Options{})
	if err == nil || h != nil {
		t.Fatalf("Start answered %v and %v for a port that is not one", h, err)
	}
	if !strings.Contains(err.Error(), `ACCOUNTS_PORT is "0"`) {
		t.Errorf("the error does not name the port:\n%v", err)
	}
	if have := dirs(t); strings.Join(have, "\n") != strings.Join(before, "\n") {
		t.Errorf("after the refused start the temporary directory holds %q, and held %q before", have, before)
	}
}

// TestOnlyAServiceIsStarted: the gateway is started by nobody's tests, and nor is the launcher or the tool.
func TestOnlyAServiceIsStarted(t *testing.T) {
	before := dirs(t)
	for _, name := range []labtls.Name{labtls.Gateway, labtls.Launcher, labtls.Tool, labtls.Name("nobody")} {
		service := standIn("")
		service.Name = name
		h, err := Start(t.Context(), service, Options{})
		if err == nil || h != nil || !strings.Contains(err.Error(), "is not a service of the lab") {
			t.Errorf("%s: Start answered %v and %v", name, h, err)
		}
	}
	if have := dirs(t); strings.Join(have, "\n") != strings.Join(before, "\n") {
		t.Errorf("after the refused starts the temporary directory holds %q, and held %q before", have, before)
	}
}

// toBeHad says whether a real engine can be had on this machine, from the machine's cache or from its publisher. When
// it cannot, it skips the test and says why. What a publisher serves that is not what was pinned fails the test.
func toBeHad(t *testing.T, engine launcher.Engine) bool {
	t.Helper()
	release, err := launcher.ReleaseOf(engine, launcher.Platform())
	if err != nil {
		t.Skipf("%s cannot be had for %s here, so the harness is not tested with it: %v", engine, launcher.Platform(), err)
	}
	cache, err := labconfig.EngineCache(labconfig.Environ())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := launcher.Fetch(t.Context(), release, cache, launcher.Publishers()); err != nil {
		if errors.Is(err, launcher.ErrDigest) {
			t.Fatalf("%s: what the publisher serves is not what is pinned: %v", release.Archive, err)
		}
		t.Skipf("%s cannot be had from its publisher, so the harness is not tested with it here: %v", release.Archive, err)
	}
	return true
}

// dirs lists what stands under the temporary directory and is named vcx-*, sorted: nothing should, between two tests.
func dirs(t *testing.T) []string {
	t.Helper()
	found, err := filepath.Glob(filepath.Join(os.TempDir(), "vcx-*"))
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(found)
	return found
}

// alive says whether a process is running.
func alive(pid int) bool {
	return syscall.Kill(pid, 0) == nil
}

// listens says whether something accepts a connection on the address.
func listens(t *testing.T, addr string) bool {
	t.Helper()
	dialer := net.Dialer{Timeout: 2 * time.Second}
	conn, err := dialer.DialContext(t.Context(), "tcp", addr)
	if err != nil {
		return false
	}
	return conn.Close() == nil
}
