package spec

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestShippedTemplatesAreFoundByName(t *testing.T) {
	src, file, ok, err := TemplatesIn("").Template("service")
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
	_, file, ok, err := TemplatesIn(dir).Template("health")
	if err != nil || !ok || file != path {
		t.Fatalf("health: file = %q, ok = %v, err = %v", file, ok, err)
	}
	names := TemplatesIn(dir).Names()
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
	_, _, _, err := TemplatesIn(dir).Template("service")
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
		names := TemplatesIn(dir).Names()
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
		src := TemplatesIn(dir)
		if _, _, ok, err := src.Template("service"); !ok || err != nil {
			t.Errorf("beside a directory named %s: ok = %v, err = %v", name, ok, err)
		}
		if names := src.Names(); !slices.Contains(names, "service") {
			t.Errorf("beside a directory named %s, Names() = %v", name, names)
		}
	}
}

func TestAMissingTemplateIsNotAnError(t *testing.T) {
	_, _, ok, err := TemplatesIn(t.TempDir()).Template("nope")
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
	_, _, ok, err := TemplatesIn(dir).Template("health")
	if err == nil || ok {
		t.Errorf("ok = %v, err = %v; want an error, not not-found", ok, err)
	}
}

func TestATemplateNameThatWalksOutOfTheDirIsRefused(t *testing.T) {
	_, _, ok, err := TemplatesIn(t.TempDir()).Template("../x")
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
	_, _, ok, err := TemplatesIn(dir).Template("Health")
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
		_, _, _, err := TemplatesIn(dir).Template(name)
		if err == nil || !strings.Contains(err.Error(), "Service.yaml has the name of a template perch ships (perch's service.yaml)") {
			t.Errorf("%s: err = %v, want a refusal naming both files", name, err)
		}
	}
}
