package spec

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
)

func TestShippedTemplatesAreFoundByName(t *testing.T) {
	src, file, ok, err := TemplatesIn("", "").Template("service")
	if err != nil || !ok {
		t.Fatalf("service: ok = %v, err = %v", ok, err)
	}
	if !strings.Contains(string(src), "launchagent:") {
		t.Errorf("service.yaml does not declare a launchagent watch:\n%s", src)
	}
	if !strings.Contains(file, "service.yaml") {
		t.Errorf("file = %q, want it to name service.yaml", file)
	}
}

func TestARepoTemplateIsFoundBesideTheShippedOnes(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "health.yaml")
	if err := os.WriteFile(path, []byte("watch: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, file, ok, err := TemplatesIn(dir, dir).Template("health")
	if err != nil || !ok || file != path {
		t.Fatalf("health: file = %q, ok = %v, err = %v", file, ok, err)
	}
	names := TemplatesIn(dir, dir).Names()
	if !slices.Contains(names, "health") || !slices.Contains(names, "service") {
		t.Errorf("Names() = %v, want both the repo's and perch's", names)
	}
}

// A reader of menubar.yaml could not tell which service runs, and a fix to the
// shipped one would silently never arrive.
func TestARepoTemplateCannotTakeAShippedName(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "service.yaml"), []byte("watch: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, _, err := TemplatesIn(dir, dir).Template("service")
	if err == nil || !strings.Contains(err.Error(), "perch ships") {
		t.Errorf("err = %v, want a refusal naming the shipped template", err)
	}
	if err != nil && !strings.Contains(err.Error(), "perch's service.yaml") {
		t.Errorf("err = %v, want it to name the shipped file too", err)
	}
}

// Names() is what use: could ask for, and a shipped name a repo file collides
// with is refused in every case it could be asked for in.
func TestAShadowedTemplateIsNotListed(t *testing.T) {
	for _, file := range []string{"service.yaml", "Service.yaml"} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, file), []byte("watch: {}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		names := TemplatesIn(dir, dir).Names()
		if slices.ContainsFunc(names, func(n string) bool { return strings.EqualFold(n, "service") }) {
			t.Errorf("beside %s, Names() = %v, want no service", file, names)
		}
	}
}

func TestADirectoryDoesNotShadowAShippedTemplate(t *testing.T) {
	for _, name := range []string{"service.yaml", "Service.yaml"} {
		dir := t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
		src := TemplatesIn(dir, dir)
		if _, _, ok, err := src.Template("service"); !ok || err != nil {
			t.Errorf("beside a directory named %s: ok = %v, err = %v", name, ok, err)
		}
		if names := src.Names(); !slices.Contains(names, "service") {
			t.Errorf("beside a directory named %s, Names() = %v", name, names)
		}
	}
}

func TestAMissingTemplateIsNotAnError(t *testing.T) {
	_, _, ok, err := TemplatesIn(t.TempDir(), "").Template("nope")
	if ok || err != nil {
		t.Errorf("ok = %v, err = %v; want not found and no error", ok, err)
	}
}

// A directory named health.yaml is a real error, not simply an absent
// template: the repo author has something there, just not what use: wants.
func TestATemplateThatIsADirectoryIsAnError(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "health.yaml"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, _, ok, err := TemplatesIn(dir, dir).Template("health")
	if err == nil || ok {
		t.Errorf("ok = %v, err = %v; want an error, not not-found", ok, err)
	}
}

func TestATemplateNameThatWalksOutOfTheDirIsRefused(t *testing.T) {
	_, _, ok, err := TemplatesIn(t.TempDir(), "").Template("../x")
	if err == nil || ok {
		t.Errorf("ok = %v, err = %v; want a refusal, not a lookup", ok, err)
	}
}

// Lookup goes by the directory's own entry names, so on a case-insensitive
// filesystem as on any other, use: gets the file it names and no other.
func TestARepoTemplateIsFoundOnlyByItsExactName(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "health.yaml"), []byte("watch: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, ok, err := TemplatesIn(dir, dir).Template("Health")
	if ok || err != nil {
		t.Errorf("Health: ok = %v, err = %v; want not found and no error", ok, err)
	}
}

func TestARepoTemplateCannotTakeAShippedNameInAnotherCase(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Service.yaml"), []byte("watch: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Service", "service"} {
		_, _, _, err := TemplatesIn(dir, dir).Template(name)
		if err == nil || !strings.Contains(err.Error(), "Service.yaml has the name of a template perch ships (perch's service.yaml)") {
			t.Errorf("%s: err = %v, want a refusal naming both files", name, err)
		}
	}
}

// A build has to answer the same in every checkout, and a link out of this one
// reads what the next may not have.
func TestATemplateLinkedFromOutsideTheRepoIsRefused(t *testing.T) {
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "health.yaml"), []byte("watch: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(outside, "templates"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "templates", "health.yaml"), []byte("watch: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, link := range map[string]struct{ from, to string }{
		"the file":          {"menubar/templates/health.yaml", "health.yaml"},
		"menubar/templates": {"menubar/templates", "templates"},
		"menubar":           {"menubar", "."},
	} {
		root := t.TempDir()
		from := filepath.Join(root, filepath.FromSlash(link.from))
		if err := os.MkdirAll(filepath.Dir(from), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(outside, link.to), from); err != nil {
			t.Fatal(err)
		}
		src := TemplatesIn(root, filepath.Join(root, "menubar", "templates"))
		_, _, ok, err := src.Template("health")
		if ok || err == nil || !strings.Contains(err.Error(), "outside the project") || !strings.Contains(err.Error(), "copy") {
			t.Errorf("%s linked: ok = %v, err = %v, want the link refused", name, ok, err)
		}
		// With the directory itself refused, so is every shipped name.
		want := []string{"service"}
		if name != "the file" {
			want = nil
		}
		if names := src.Names(); !slices.Equal(names, want) {
			t.Errorf("%s linked: Names() = %v, want %v", name, names, want)
		}
	}
}

// Adding an empty templates/ to the shared directory must not turn a build that
// worked into one that is refused.
func TestAMenubarLinkedOutsideTheRepoIsRefusedWithoutTemplates(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "menubar")); err != nil {
		t.Fatal(err)
	}
	src := TemplatesIn(root, filepath.Join(root, "menubar", "templates"))
	_, _, ok, without := src.Template("service")
	if ok || without == nil || !strings.Contains(without.Error(), "outside the project") {
		t.Fatalf("without templates/: ok = %v, err = %v, want the link refused", ok, without)
	}
	if err := os.Mkdir(filepath.Join(outside, "templates"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, ok, with := src.Template("service"); ok || with == nil || with.Error() != without.Error() {
		t.Errorf("with templates/: ok = %v, err = %v, want %v", ok, with, without)
	}
}

// What a link out of the repo leads to is not looked at, so it cannot decide
// whether the link stands in the shipped template's way.
func TestALinkOutOfTheRepoBlocksAShippedNameWhateverItsTarget(t *testing.T) {
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "file"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(outside, "dir"), 0o755); err != nil {
		t.Fatal(err)
	}
	for target, want := range map[string]string{"file": "outside the project", "dir": "outside the project", "missing": "no such file"} {
		for _, link := range []string{"service.yaml", "Service.yaml"} {
			dir := t.TempDir()
			path := filepath.Join(dir, link)
			if err := os.Symlink(filepath.Join(outside, target), path); err != nil {
				t.Fatal(err)
			}
			src := TemplatesIn(dir, dir)
			if _, _, ok, err := src.Template("service"); ok || err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), path) {
				t.Errorf("%s linked to a %s: ok = %v, err = %v, want %s refused", link, target, ok, err, path)
			}
			if names := src.Names(); len(names) != 0 {
				t.Errorf("%s linked to a %s: Names() = %v, want none", link, target, names)
			}
		}
	}
}

// The shipped template must not stand in for a repo's own that a moved menubar/
// has put out of reach. A directory that is not there hides nothing.
func TestTemplatesBehindABrokenMenubarLinkAreReported(t *testing.T) {
	root := t.TempDir()
	menubar := filepath.Join(root, "menubar")
	src := TemplatesIn(root, filepath.Join(menubar, "templates"))
	if _, _, ok, err := src.Template("service"); !ok || err != nil {
		t.Errorf("no menubar/: ok = %v, err = %v, want the shipped template", ok, err)
	}
	if err := os.Symlink("moved", menubar); err != nil {
		t.Fatal(err)
	}
	if _, _, ok, err := src.Template("service"); ok || err == nil || !strings.Contains(err.Error(), "stat "+menubar+":") {
		t.Errorf("broken menubar link: ok = %v, err = %v, want the link named", ok, err)
	}
	if names := src.Names(); len(names) != 0 {
		t.Errorf("broken menubar link: Names() = %v, want none", names)
	}
	if err := os.Mkdir(filepath.Join(root, "moved"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, ok, err := src.Template("service"); !ok || err != nil {
		t.Errorf("menubar linked to a directory without templates/: ok = %v, err = %v, want the shipped template", ok, err)
	}
}

// Opening a pipe nobody writes to would hold the build forever.
func TestATemplateThatIsAPipeIsRefused(t *testing.T) {
	dir := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(dir, "health.yaml"), 0o644); err != nil {
		t.Fatal(err)
	}
	src := TemplatesIn(dir, dir)
	if _, _, ok, err := src.Template("health"); ok || err == nil || !strings.Contains(err.Error(), "health.yaml is not a regular file") {
		t.Errorf("ok = %v, err = %v, want the pipe refused", ok, err)
	}
	if _, _, ok, err := src.Template("service"); !ok || err != nil {
		t.Errorf("service beside it: ok = %v, err = %v", ok, err)
	}
	if names := src.Names(); !slices.Equal(names, []string{"service"}) {
		t.Errorf("Names() = %v, want only service", names)
	}
}

func TestATemplateThatCannotBeReadIsNotListed(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads any file")
	}
	dir := t.TempDir()
	for name, mode := range map[string]os.FileMode{"health.yaml": 0, "other.yaml": 0o644} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("watch: {}\n"), mode); err != nil {
			t.Fatal(err)
		}
	}
	src := TemplatesIn(dir, dir)
	if names := src.Names(); !slices.Equal(names, []string{"other", "service"}) {
		t.Errorf("Names() = %v, want other and service", names)
	}
	if _, _, ok, err := src.Template("health"); ok || !errors.Is(err, fs.ErrPermission) {
		t.Errorf("ok = %v, err = %v, want permission denied", ok, err)
	}
}

func TestATemplateLinkedWithinTheRepoIsRead(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "menubar", "templates")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "shared.yaml"), []byte("watch: {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../../shared.yaml", filepath.Join(dir, "health.yaml")); err != nil {
		t.Fatal(err)
	}
	if _, _, ok, err := TemplatesIn(root, dir).Template("health"); !ok || err != nil {
		t.Errorf("ok = %v, err = %v, want the linked file read", ok, err)
	}
}
