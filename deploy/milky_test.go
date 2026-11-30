package deploy_test

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A stand-in for docker. The "running" file holds the digest of the bot's container. What a version
// does is chosen by files named after its digest's first letter: broken-a never becomes ready,
// nobackup-a cannot copy the database, and nopull-a cannot be downloaded.
const fakeDocker = `#!/bin/bash
set -u
here=$FAKE_DOCKER
echo "$*" >>"$here/calls"
digest=""
for arg in "$@"; do
  case $arg in
    *@sha256:*) digest=${arg#*@sha256:} ;;
    --entrypoint) backup=1 ;;
  esac
done
version=${digest:0:1}
case $1 in
  pull) [[ ! -e $here/nopull-$version ]] ;;
  run)
    if [[ -n ${backup:-} ]]; then
      [[ ! -e $here/nobackup-$version ]] || exit 1
      [[ ! -e $here/nobackup-stopped || -e $here/running ]] || exit 1
      cp "$MILKY_ROOT/data/gifts.sqlite" "$MILKY_ROOT/data/.backup.sqlite"
    else
      [[ ! -e $here/running ]] || exit 125
      echo "$version" >"$here/running"
      echo "written by $version" >"$MILKY_ROOT/data/gifts.sqlite.seen"
      [[ ! -e $here/broken-$version ]] || echo "damaged by $version" >"$MILKY_ROOT/data/gifts.sqlite"
    fi ;;
  stop) [[ -e $here/running ]] ;;
  rm) rm -f "$here/running" ;;
  inspect)
    [[ -e $here/running ]] || exit 1
    echo "true 0" ;;
  logs)
    echo "secret player data"
    [[ -e $here/broken-$(cat "$here/running") ]] || echo "Discord bot ready" ;;
  images)
    for v in a b c; do echo "ghcr.io/niltonduarte/milky-xmas sha256:$(printf "$v%.0s" {1..64})"; done
    echo "ices2/disparabot sha256:$(printf 'd%.0s' {1..64})" ;;
esac
`

type machine struct {
	t    *testing.T
	root string
	fake string
	env  []string
}

func newMachine(t *testing.T) machine {
	t.Helper()
	if _, err := exec.LookPath("flock"); err != nil {
		t.Skip("flock is not available")
	}
	m := machine{t: t, root: t.TempDir(), fake: t.TempDir()}
	m.write(filepath.Join(m.fake, "docker"), fakeDocker, 0o700)
	if err := os.Mkdir(filepath.Join(m.root, "data"), 0o700); err != nil {
		t.Fatal(err)
	}
	m.write(filepath.Join(m.root, "bot.env"), "DISCORD_BOT_TOKEN=x\n", 0o600)
	m.env = append(os.Environ(), "PATH="+m.fake+":"+os.Getenv("PATH"), "FAKE_DOCKER="+m.fake,
		"MILKY_ROOT="+m.root, "MILKY_READY_SECONDS=1", "MILKY_OWNER="+owner(t))
	return m
}

func owner(t *testing.T) string {
	out, err := exec.Command("id", "-u").Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

func (m machine) write(path, text string, mode os.FileMode) {
	m.t.Helper()
	if err := os.WriteFile(path, []byte(text), mode); err != nil {
		m.t.Fatal(err)
	}
}

func (m machine) when(behaviors ...string) {
	for _, name := range behaviors {
		m.write(filepath.Join(m.fake, name), "", 0o600)
	}
}

func (m machine) read(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func (m machine) data(text string) {
	m.write(filepath.Join(m.root, "data", "gifts.sqlite"), text, 0o600)
}
func (m machine) saved() string   { return m.read(filepath.Join(m.root, "data", "gifts.sqlite")) }
func (m machine) running() string { return m.read(filepath.Join(m.fake, "running")) }
func (m machine) calls() string   { return m.read(filepath.Join(m.fake, "calls")) }
func (m machine) current() string {
	return strings.TrimPrefix(m.read(filepath.Join(m.root, "current")), "sha256:")
}

func (m machine) request(text string) (string, string, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command("bash", "milky.sh", text)
	cmd.Env, cmd.Stdout, cmd.Stderr = m.env, &stdout, &stderr
	err := cmd.Run()
	if strings.Contains(stdout.String()+stderr.String(), "secret") {
		m.t.Error("printed the bot's log")
	}
	return stdout.String(), stderr.String(), err
}

func digest(version string) string { return "sha256:" + strings.Repeat(version, 64) }

func (m machine) mustDeploy(version string) {
	m.t.Helper()
	if _, stderr, err := m.request("deploy " + digest(version)); err != nil {
		m.t.Fatalf("deploy %s: %v %s", version, err, stderr)
	}
}

func TestFirstDeploy(t *testing.T) {
	m := newMachine(t)
	m.mustDeploy("a")
	if m.running() != "a" || m.current() != strings.Repeat("a", 64) {
		t.Errorf("running %q, current %q", m.running(), m.current())
	}
	if strings.Contains(m.calls(), "--entrypoint") {
		t.Error("backed up a database that does not exist")
	}
	for _, flag := range []string{"--restart unless-stopped", "--read-only", "--cap-drop ALL", "--memory 256m", "--env-file " + m.root + "/bot.env"} {
		if !strings.Contains(m.calls(), flag) {
			t.Errorf("container started without %q", flag)
		}
	}
}

func TestDeployKeepsTheDataAndOnlyTidiesItsOwnImages(t *testing.T) {
	m := newMachine(t)
	m.mustDeploy("a")
	m.data("gifts")
	m.mustDeploy("b")
	m.mustDeploy("c")
	if m.running() != "c" || m.saved() != "gifts" {
		t.Errorf("running %q with %q", m.running(), m.saved())
	}
	calls := m.calls()
	if !strings.Contains(calls, "rmi ghcr.io/niltonduarte/milky-xmas@"+digest("a")) {
		t.Error("kept an old image")
	}
	last := calls[strings.LastIndex(calls, "images --digests"):]
	if strings.Contains(last, digest("b")) || strings.Contains(last, digest("c")) || strings.Contains(calls, "disparabot") || strings.Contains(calls, "prune") {
		t.Errorf("removed an image it should keep:\n%s", last)
	}
}

func TestFailedDeploys(t *testing.T) {
	for _, test := range []struct {
		name      string
		behaviors []string
		says      string
		stopped   bool
	}{
		{"image cannot be downloaded", []string{"nopull-b"}, "nothing changed", false},
		{"database cannot be copied", []string{"nobackup-a"}, "nothing changed", false},
		{"database cannot be copied after the stop", []string{"nobackup-stopped"}, "the previous version is running", true},
		{"bot does not become ready", []string{"broken-b"}, "the previous version and its data are back", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			m := newMachine(t)
			m.mustDeploy("a")
			m.data("gifts")
			before := len(m.calls())
			m.when(test.behaviors...)
			_, stderr, err := m.request("deploy " + digest("b"))
			if err == nil || !strings.Contains(stderr, test.says) {
				t.Errorf("error = %v %q, want %q", err, stderr, test.says)
			}
			if m.running() != "a" || m.current() != strings.Repeat("a", 64) || m.saved() != "gifts" {
				t.Errorf("running %q, current %q, data %q", m.running(), m.current(), m.saved())
			}
			if stopped := strings.Contains(m.calls()[before:], "stop "); stopped != test.stopped {
				t.Errorf("stopped the running bot = %t, want %t", stopped, test.stopped)
			}
		})
	}
}

func TestFirstDeployThatDoesNotBecomeReady(t *testing.T) {
	m := newMachine(t)
	m.when("broken-a")
	_, stderr, err := m.request("deploy " + digest("a"))
	if err == nil || !strings.Contains(stderr, "no previous version") || m.running() != "" || m.current() != "" || m.saved() != "" {
		t.Errorf("error %v %q, running %q, current %q, data %q", err, stderr, m.running(), m.current(), m.saved())
	}
	m.mustDeploy("b")
}

func TestPreviousVersionAlsoFails(t *testing.T) {
	m := newMachine(t)
	m.mustDeploy("a")
	m.when("broken-a", "broken-b")
	_, stderr, err := m.request("deploy " + digest("b"))
	if err == nil || !strings.Contains(stderr, "previous version did not start") {
		t.Errorf("error = %v %q", err, stderr)
	}
}

func TestDeployBeforeSetup(t *testing.T) {
	m := newMachine(t)
	os.Remove(filepath.Join(m.root, "bot.env"))
	if _, stderr, err := m.request("deploy " + digest("a")); err == nil || !strings.Contains(stderr, "not set up") || m.calls() != "" {
		t.Errorf("error = %v %q, calls %q", err, stderr, m.calls())
	}
}

func TestRefusedRequests(t *testing.T) {
	m := newMachine(t)
	for _, request := range []string{
		"", "bash", "deploy", "deploy latest", "deploy sha256:abc", "deploy " + digest("A"),
		"deploy " + digest("a") + " --privileged", "deploy " + digest("a") + "; id", "deploy evil/image@" + digest("a"),
		"backup /etc/passwd", "status; id", "$(id)", "deploy " + digest("a") + "\nid", "backup\n",
	} {
		if _, stderr, err := m.request(request); err == nil || !strings.Contains(stderr, "request not allowed") {
			t.Errorf("%q: %v %q", request, err, stderr)
		}
	}
	if m.calls() != "" {
		t.Errorf("calls = %q", m.calls())
	}
}

func TestBackupRequest(t *testing.T) {
	m := newMachine(t)
	if _, _, err := m.request("backup"); err == nil {
		t.Error("backed up before the first deploy")
	}
	m.mustDeploy("a")
	m.data("gifts")
	stdout, stderr, err := m.request("backup")
	if err != nil {
		t.Fatalf("%v %s", err, stderr)
	}
	reader, err := gzip.NewReader(strings.NewReader(stdout))
	if err != nil {
		t.Fatal(err)
	}
	if copied, err := io.ReadAll(reader); err != nil || string(copied) != "gifts" {
		t.Errorf("backup = %q, %v", copied, err)
	}
	if m.running() != "a" {
		t.Error("stopped the bot")
	}
	if _, err := os.Stat(filepath.Join(m.root, "on-demand.sqlite")); !errors.Is(err, os.ErrNotExist) {
		t.Error("left a copy behind")
	}
	m.when("nobackup-a")
	if stdout, _, err := m.request("backup"); err == nil || stdout != "" {
		t.Errorf("failed backup = %q, %v", stdout, err)
	}
}

func TestRequestsWaitForEachOther(t *testing.T) {
	m := newMachine(t)
	holder := exec.Command("flock", filepath.Join(m.root, "lock"), "sleep", "1")
	if err := holder.Start(); err != nil {
		t.Fatal(err)
	}
	defer holder.Wait()
	time.Sleep(200 * time.Millisecond)
	begin := time.Now()
	m.mustDeploy("a")
	if waited := time.Since(begin); waited < 500*time.Millisecond {
		t.Errorf("did not wait for the other request (%v)", waited)
	}
}
