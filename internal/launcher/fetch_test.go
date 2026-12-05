package launcher

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/ulikunitz/xz"
)

// An entry is one of an archive a test makes.
type entry struct {
	kind byte
	name string
	data string
	mode int64
	link string
}

// file is an executable under bin/, and a plain file anywhere else.
func file(name, data string) entry {
	mode := int64(0o644)
	if strings.HasPrefix(name, "bin/") || strings.Contains(name, "/bin/") {
		mode = 0o755
	}
	return entry{tar.TypeReg, name, data, mode, ""}
}

func link(name, target string) entry {
	return entry{tar.TypeSymlink, name, "", 0o777, target}
}

// archiveOf is an archive made for a test from its entries: gzip by .tgz or .tar.gz, xz by .tar.xz.
func archiveOf(t *testing.T, name string, entries ...entry) []byte {
	t.Helper()
	var out bytes.Buffer
	var stream io.Writer = &out
	var closeStream func() error
	switch {
	case strings.HasSuffix(name, ".xz"):
		compressed, err := xz.NewWriter(&out)
		if err != nil {
			t.Fatal(err)
		}
		stream, closeStream = compressed, compressed.Close
	case strings.HasSuffix(name, ".gz"), strings.HasSuffix(name, ".tgz"):
		compressed := gzip.NewWriter(&out)
		stream, closeStream = compressed, compressed.Close
	default:
		t.Fatalf("%s is neither gzip nor xz", name)
	}
	tarball := tar.NewWriter(stream)
	for _, e := range entries {
		header := &tar.Header{Typeflag: e.kind, Name: e.name, Mode: e.mode, Linkname: e.link}
		if e.kind == tar.TypeReg {
			header.Size = int64(len(e.data))
		}
		if err := tarball.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if e.kind == tar.TypeReg {
			if _, err := tarball.Write([]byte(e.data)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tarball.Close(); err != nil {
		t.Fatal(err)
	}
	if err := closeStream(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// sumOf is the SHA-256 of some bytes, as hex.
func sumOf(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// A fake is an archive a test made, and the release pinned against it exactly as it is. The archive holds one
// directory, named unlike the archive, as MongoDB's for macOS are; the executable under bin/, the content given; and
// a link inside.
type fake struct {
	Release
	archives map[string][]byte
}

// The content of a fake's executable, when a test does not give one.
const executable = "the executable, as the archive holds it"

var formats = []struct {
	engine Engine
	name   string
}{
	{MongoDB, "mongodb-macos-arm64-8.2.6.tgz"},
	{MySQL, "mysql-8.4.9-macos15-arm64.tar.gz"},
	{MySQL, "mysql-8.4.9-linux-glibc2.17-x86_64-minimal.tar.xz"},
}

func made(t *testing.T, engine Engine, name string, content []byte) fake {
	t.Helper()
	version, path, binary := MongoDBVersion, "osx/"+name, "bin/mongod"
	if engine == MySQL {
		version, path, binary = MySQLVersion, name, "bin/mysqld"
	}
	data := archiveOf(t, name, file("a-directory-of-its-own/"+binary, string(content)),
		file("a-directory-of-its-own/bin/other", "another file"), link("a-directory-of-its-own/lib/one", "one.1"))
	r := Release{engine, version, darwinArm64, path, sumOf(data), binary, sumOf(content)}
	return fake{r, map[string][]byte{path: data}}
}

// serve holds archives by their path under the source, and answers a source on the loopback that counts what is
// read from it.
func serve(t *testing.T, archives map[string][]byte) (Source, *int) {
	t.Helper()
	dir := t.TempDir()
	for path, data := range archives {
		full := filepath.Join(dir, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	reads := new(int)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*reads++
		noteAs("source", "served", r.URL.Path)
		http.FileServer(http.Dir(dir)).ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	return Source{MongoDB: server.URL, MySQL: server.URL}, reads
}

// homeOf is where a release is installed in a cache.
func homeOf(cache string, r Release) string {
	return filepath.Join(cache, string(r.Engine), r.Version, strings.ReplaceAll(r.Platform, "/", "-"))
}

// names lists what is under a directory, relative to it and sorted.
func names(t *testing.T, dir string) []string {
	t.Helper()
	var found []string
	if err := filepath.WalkDir(dir, func(path string, _ os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, _ := filepath.Rel(dir, path)
		found = append(found, relative)
		return nil
	}); err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	sort.Strings(found)
	return found
}

func equal(a, b []string) bool {
	return strings.Join(a, "\n") == strings.Join(b, "\n")
}

func TestReleaseOfPinsEveryPlatformAndRefusesTheRestByName(t *testing.T) {
	for _, engine := range Engines() {
		version := MongoDBVersion
		if engine == MySQL {
			version = MySQLVersion
		}
		for _, platform := range []string{darwinArm64, darwinAmd64, linuxAmd64, linuxArm64} {
			r, err := ReleaseOf(engine, platform)
			if err != nil {
				t.Fatalf("%s %s: %v", engine, platform, err)
			}
			if r.Engine != engine || r.Version != version || r.Platform != platform {
				t.Errorf("the release says %s %s %s", r.Engine, r.Version, r.Platform)
			}
			for _, sum := range []string{r.Sum, r.BinarySum} {
				if decoded, err := hex.DecodeString(sum); err != nil || len(decoded) != sha256.Size {
					t.Errorf("%s %s: %q is not a SHA-256", engine, platform, sum)
				}
			}
			if !strings.HasSuffix(r.Archive, ".tgz") && !strings.HasSuffix(r.Archive, ".tar.gz") && !strings.HasSuffix(r.Archive, ".tar.xz") {
				t.Errorf("%s %s: %q is not an archive the launcher reads", engine, platform, r.Archive)
			}
			if !strings.Contains(r.Archive, version) {
				t.Errorf("%s %s: %q is not the version's archive", engine, platform, r.Archive)
			}
		}
		if _, err := ReleaseOf(engine, Platform()); err != nil {
			t.Errorf("this machine's platform, %s, has no release of %s: %v", Platform(), engine, err)
		}
	}
	if MongoDBVersion != "8.2.6" || MySQLVersion != "8.4.9" {
		t.Errorf("the versions are %s and %s, not the first lab's", MongoDBVersion, MySQLVersion)
	}

	for _, refused := range []struct {
		engine          Engine
		platform, names string
	}{
		{MySQL, "windows/amd64", "mysql" + " " + "windows/amd64"},
		{MongoDB, "linux/riscv64", "mongodb" + " " + "linux/riscv64"},
		{MongoDB, "", `""`},
		{"redis", linuxAmd64, `"redis"`},
	} {
		_, err := ReleaseOf(refused.engine, refused.platform)
		if err == nil {
			t.Errorf("%s for %q was not refused", refused.engine, refused.platform)
			continue
		}
		for _, name := range strings.Split(refused.names, " ") {
			if !strings.Contains(err.Error(), name) {
				t.Errorf("the error %q does not name %s", err, name)
			}
		}
	}
}

func TestFetchChecksTheArchiveThenTheExecutableAndKeepsWhatItFetched(t *testing.T) {
	for _, f := range formats {
		t.Run(f.name, func(t *testing.T) {
			archive := made(t, f.engine, f.name, []byte(executable))
			source, reads := serve(t, archive.archives)
			cache := t.TempDir()
			// What an interrupted fetch may have left in the cache.
			for _, stale := range []string{".part", ".archive"} {
				if err := os.MkdirAll(homeOf(cache, archive.Release)+stale, 0o755); err != nil {
					t.Fatal(err)
				}
			}

			bin, err := Fetch(t.Context(), archive.Release, cache, source)
			if err != nil {
				t.Fatalf("Fetch: %v", err)
			}
			home := homeOf(cache, archive.Release)
			if bin != filepath.Join(home, archive.Binary) {
				t.Errorf("the executable is at %s, not under %s", bin, home)
			}
			got, err := os.ReadFile(bin)
			if err != nil || string(got) != executable {
				t.Errorf("the executable reads %q, %v", got, err)
			}
			if info, err := os.Stat(bin); err != nil || info.Mode()&0o111 == 0 {
				t.Errorf("the executable is not one to run: %v, %v", info, err)
			}
			base := strings.TrimPrefix(home, cache+"/")
			want := []string{".", string(f.engine), string(f.engine) + "/" + archive.Version, base, base + "/bin", base + "/bin/other", base + "/" + archive.Binary, base + "/lib", base + "/lib/one"}
			sort.Strings(want)
			if have := names(t, cache); !equal(have, want) {
				t.Errorf("the cache holds\n%q\nand was expected as\n%q", have, want)
			}
			if target, err := os.Readlink(filepath.Join(home, "lib", "one")); err != nil || target != "one.1" {
				t.Errorf("the link reads %q, %v", target, err)
			}
			if *reads != 1 {
				t.Errorf("the source was read %d times, not once", *reads)
			}

			again, err := Fetch(t.Context(), archive.Release, cache, source)
			if err != nil || again != bin {
				t.Errorf("a second Fetch answered %s, %v", again, err)
			}
			if *reads != 1 {
				t.Errorf("a second Fetch read the source again: %d times", *reads)
			}
		})
	}
}

// escapingOf is an archive holding the executable and one more entry: the one a test names.
func escapingOf(t *testing.T, name string, one entry) []byte {
	t.Helper()
	return archiveOf(t, name, file("top/bin/mongod", "the executable, as the archive holds it"), one)
}

func TestFetchRefusesWhatIsNotPinnedAndLeavesNothing(t *testing.T) {
	const name = "mongodb-macos-arm64-8.2.6.tgz"
	escaping := archiveOf(t, name, file("top/bin/mongod", "the executable, as the archive holds it"), link("top/bin/away", "../../../elsewhere"), file("top/escape", "out"))
	for caseName, c := range map[string]struct {
		archive []byte
		pin     func(*Release)
		want    string
		digest  bool
	}{
		"an archive unlike its digest":              {nil, func(r *Release) { r.Sum = strings.Repeat("0", 64) }, "the archive the source served", true},
		"an archive that is checked, then unpacked": {escaping, func(r *Release) { r.Sum = strings.Repeat("0", 64) }, "the archive the source served", true},
		"an executable unlike its digest":           {nil, func(r *Release) { r.BinarySum = strings.Repeat("0", 64) }, "the executable the archive holds", true},
		"an archive holding no executable":          {nil, func(r *Release) { r.Binary = "bin/mongosh" }, "the executable the archive holds", false},
		"an archive holding two directories":        {archiveOf(t, name, file("one/bin/mongod", "x"), file("two/other", "y")), func(r *Release) {}, "2 entries at its top", false},
		"an archive that is not one":                {[]byte("not an archive at all"), func(r *Release) {}, "is not gzip", false},
		"an archive that escapes its directory":     {escaping, func(*Release) {}, "does not stay inside", false},
		"an entry named out of the archive":         {escapingOf(t, name, file("../escape", "out")), func(*Release) {}, "../escape", false},
		"an entry named by an absolute path":        {escapingOf(t, name, file("/escape", "out")), func(*Release) {}, "/escape", false},
		"a link to an absolute path":                {escapingOf(t, name, link("top/bin/away", "/elsewhere")), func(*Release) {}, "/elsewhere", false},
		"a link out of the archive":                 {escapingOf(t, name, link("top/bin/away", "../../../elsewhere")), func(*Release) {}, "does not stay inside", false},
	} {
		t.Run(caseName, func(t *testing.T) {
			archive := made(t, MongoDB, name, []byte(executable))
			if c.archive != nil {
				// An archive of the test's own is pinned as it is, unless the case says otherwise.
				archive.archives[archive.Archive] = c.archive
				archive.Release.Sum = sumOf(c.archive)
			}
			c.pin(&archive.Release)
			source, _ := serve(t, archive.archives)
			parent := t.TempDir()
			cache := filepath.Join(parent, "cache")
			_, err := Fetch(t.Context(), archive.Release, cache, source)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("Fetch answered %v, and was expected to name %q", err, c.want)
			}
			if errors.Is(err, ErrDigest) != c.digest {
				t.Errorf("ErrDigest is in the error %t of the time, expected %t: %v", errors.Is(err, ErrDigest), c.digest, err)
			}
			for _, left := range names(t, cache) {
				if strings.Contains(left, ".part") || strings.Contains(left, ".archive") {
					t.Errorf("the failed fetch left %s in the cache", left)
				}
			}
			if have := names(t, parent); !equal(have, []string{".", "cache"}) {
				t.Errorf("something of the archive escaped the cache: %q", have)
			}
		})
	}
}

func TestFetchRefusesACorruptedCacheAndFetchesAgain(t *testing.T) {
	const name = "mongodb-macos-arm64-8.2.6.tgz"
	archive := made(t, MongoDB, name, []byte(executable))
	source, reads := serve(t, archive.archives)
	cache := t.TempDir()
	bin, err := Fetch(t.Context(), archive.Release, cache, source)
	if err != nil {
		t.Fatal(err)
	}
	for _, corrupt := range []struct {
		name string
		do   func() error
	}{
		{"a byte appended", func() error {
			f, err := os.OpenFile(bin, os.O_APPEND|os.O_WRONLY, 0o755)
			if err != nil {
				return err
			}
			defer f.Close()
			_, err = f.Write([]byte("!"))
			return err
		}},
		{"the executable replaced", func() error { return os.WriteFile(bin, []byte("something else"), 0o755) }},
		{"the executable gone", func() error { return os.Remove(bin) }},
		{"the executable unreadable", func() error { return os.Chmod(bin, 0o000) }},
	} {
		t.Run(corrupt.name, func(t *testing.T) {
			if os.Geteuid() == 0 && corrupt.name == "the executable unreadable" {
				t.Skip("root reads a file whatever its mode says")
			}
			if err := corrupt.do(); err != nil {
				t.Fatal(err)
			}
			before := *reads
			again, err := Fetch(t.Context(), archive.Release, cache, source)
			if err != nil || again != bin {
				t.Fatalf("Fetch answered %s, %v", again, err)
			}
			if *reads != before+1 {
				t.Errorf("the source was read %d times, %d before: the corrupted cache was not fetched again", *reads, before)
			}
			if got, err := os.ReadFile(bin); err != nil || string(got) != executable {
				t.Errorf("the executable reads %q, %v", got, err)
			}
			if have := names(t, cache); strings.Contains(strings.Join(have, "\n"), ".part") {
				t.Errorf("the fetch left %q", have)
			}
		})
	}
}

func TestFetchNamesWhatTheSourceAnswersAndLeavesNothing(t *testing.T) {
	const name = "mongodb-macos-arm64-8.2.6.tgz"
	archive := made(t, MongoDB, name, []byte(executable))
	missing, _ := serve(t, map[string][]byte{"osx/another.tgz": archive.archives[archive.Archive]})
	gone := httptest.NewServer(http.NotFoundHandler())
	address := gone.URL
	gone.Close()

	for caseName, c := range map[string]struct {
		source Source
		want   string
	}{
		"a source that is not a publisher's": {Source{MongoDB: "http://downloads.example.com"}, "neither a publisher over TLS nor a source on the loopback"},
		"a base URL with a query":            {Source{MongoDB: "https://fastdl.mongodb.org?x=1"}, "is not a base URL"},
		"no source named":                    {Source{}, "no source is named"},
		"a source that answers 404":          {missing, "404"},
		"a source that is gone":              {Source{MongoDB: address}, address},
	} {
		t.Run(caseName, func(t *testing.T) {
			cache := t.TempDir()
			_, err := Fetch(t.Context(), archive.Release, cache, c.source)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("Fetch answered %v, and was expected to name %q", err, c.want)
			}
			if errors.Is(err, ErrDigest) {
				t.Errorf("what the source answered was reported as a digest: %v", err)
			}
			for _, left := range names(t, cache) {
				if strings.Contains(left, ".part") || strings.Contains(left, ".archive") {
					t.Errorf("the failed fetch left %s in the cache", left)
				}
			}
		})
	}
}

func TestFetchEndsWhenItsContextDoesOrItsDownloadStalls(t *testing.T) {
	const name = "mongodb-macos-arm64-8.2.6.tgz"
	archive := made(t, MongoDB, name, []byte(executable))
	cache := t.TempDir()

	ended, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Fetch(ended, archive.Release, cache, Source{MongoDB: "https://127.0.0.1:1"}); !errors.Is(err, context.Canceled) {
		t.Errorf("Fetch with a context that has ended answered %v", err)
	}

	blocks := make(chan struct{})
	stalled := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		data := archive.archives[archive.Archive]
		_, _ = w.Write(data[:len(data)/2])
		w.(http.Flusher).Flush()
		<-blocks
	}))
	defer stalled.Close()
	defer close(blocks)
	old := Stall
	Stall = 300 * time.Millisecond
	t.Cleanup(func() { Stall = old })
	began := time.Now()
	_, err := Fetch(t.Context(), archive.Release, cache, Source{MongoDB: stalled.URL})
	if err == nil {
		t.Fatal("Fetch answered nil for a download that stalled")
	}
	if took := time.Since(began); took > 10*time.Second {
		t.Errorf("Fetch took %s to give a stalled download up", took)
	}
	for _, left := range names(t, cache) {
		if strings.Contains(left, ".part") || strings.Contains(left, ".archive") {
			t.Errorf("the stalled fetch left %s in the cache", left)
		}
	}

	ctx, cancel2 := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel2()
	if _, err := Fetch(ctx, archive.Release, cache, Source{MongoDB: stalled.URL}); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Fetch answered %v for a context that ended meanwhile", err)
	}
}

func TestASourceIsAPublisherOrTheLoopback(t *testing.T) {
	s := Publishers()
	if !strings.HasPrefix(s.MongoDB, "https://") || !strings.HasPrefix(s.MySQL, "https://cdn.mysql.com/") {
		t.Errorf("the publishers are %s and %s", s.MongoDB, s.MySQL)
	}
	r, _ := ReleaseOf(MySQL, darwinArm64)
	for base, ok := range map[string]bool{
		"https://cdn.mysql.com/archives/mysql-8.4":  true,
		"https://cdn.mysql.com/archives/mysql-8.4/": true,
		"http://127.0.0.1:4000":                     true,
		"http://localhost:4000":                     false,
		"http://[::1]:4000":                         false,
		"ftp://cdn.mysql.com":                       false,
		"https://user:pass@cdn.mysql.com":           false,
		"https://cdn.mysql.com?x=1":                 false,
		"://":                                       false,
	} {
		where, err := (Source{MySQL: base}).archive(r)
		if ok {
			if err != nil || where.String() != strings.TrimRight(base, "/")+"/"+r.Archive {
				t.Errorf("%s: %s, %v", base, where, err)
			}
		} else if err == nil {
			t.Errorf("%s was taken for a source: %s", base, where)
		}
	}
}

func ExampleReleaseOf() {
	r, _ := ReleaseOf(MongoDB, "linux/amd64")
	fmt.Println(r.Engine, r.Version, r.Archive)
	// Output: mongodb 8.2.6 linux/mongodb-linux-x86_64-ubuntu2204-8.2.6.tgz
}
