package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"github.com/orochi235/perch/v2/internal/files"
	"github.com/orochi235/perch/v2/internal/project"
	"github.com/orochi235/perch/v2/internal/schema"
	"github.com/orochi235/perch/v2/internal/spec"
	"gopkg.in/yaml.v3"
)

const schemaFile = "menubar.schema.json"

const starter = `# yaml-language-server: $schema=./%s
#
# %s's menu bar widget. ` + "`perch run`" + ` puts it in the foreground to look at;
# ` + "`perch install`" + ` builds it and hands it to launchd. The guide and the schema
# reference are at https://michaelbaker.tech/perch/.

app:
  name: %s
  id: %s
  icon: circle
  interval: 30s

menu:
  - text: %s
`

var notInID = regexp.MustCompile(`[^a-z0-9.-]+`)

// defaultID turns a directory name into a bundle id spec.Parse accepts. A name
// with characters outside ASCII that tell it from another, which an id cannot
// hold, gets a hash of itself in their place: 天気 and 時計 are two apps, and one
// id would have the second replace the first's LaunchAgent.
func defaultID(name string) string {
	part := strings.Trim(notInID.ReplaceAllString(strings.ToLower(name), "-"), "-.")
	if part == "" {
		part = "app"
	}
	if strings.ContainsFunc(name, func(r rune) bool {
		return r > unicode.MaxASCII && unicode.In(r, unicode.L, unicode.N, unicode.M, unicode.S)
	}) {
		part += fmt.Sprintf("-%x", sha256.Sum256([]byte(name)))[:9]
	}
	return "dev." + part + ".menubar"
}

func runInit(args []string, e *env) error {
	fs, dir := flags("init")
	name := fs.String("name", "", "app.name (defaults to the directory's name)")
	id := fs.String("id", "", "app.id, the bundle id and LaunchAgent label (defaults to dev.<name>.menubar)")
	if err := parse(fs, args, e); err != nil {
		return err
	}
	root, err := enter(*dir)
	if err != nil {
		return err
	}
	if root, err = filepath.Abs(root); err != nil {
		return err
	}
	if *name == "" {
		*name = filepath.Base(root)
	}
	if *id == "" {
		*id = defaultID(*name)
	}

	body := fmt.Sprintf(starter, schemaFile, yamlScalar(*name), yamlScalar(*name), yamlScalar(*id), yamlScalar(literalText(*name)))
	if _, err := spec.Parse([]byte(body)); err != nil {
		return fmt.Errorf("%w; pick another with -name or -id", err)
	}

	s := catchStops() // so that Ctrl-C leaves no staged file behind
	defer s.release()
	// Held from the first look to the last write, so that inits take turns.
	unlock, _, err := files.LockDir(s.ctx, root, func() {
		fmt.Fprintln(e.out, "waiting for another perch init here…")
	})
	if err != nil {
		return err
	}
	defer unlock()
	specPath := filepath.Join(root, project.SpecFile)
	// Lstat, because a link that leads nowhere is still in the way.
	if _, err := os.Lstat(specPath); err == nil {
		return fmt.Errorf("%s already exists", specPath)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	schemaPath := filepath.Join(root, schemaFile)
	kept, err := hasSchema(schemaPath)
	if err != nil {
		return err
	}

	// The spec goes last: init refuses a directory that has one, so a failure
	// after it was written could not be retried.
	if !kept {
		err := writeNew(schemaPath, []byte(schema.JSON()), e.out)
		if errors.Is(err, os.ErrExist) {
			// Another program's, just now, and no more sure to be a schema.
			var here error
			if kept, here = hasSchema(schemaPath); here != nil {
				return here
			}
		}
		if err != nil && !kept {
			return err
		}
	}
	if stop := s.caught(); stop != nil {
		return stop
	}
	if err := writeNew(specPath, []byte(body), e.out); errors.Is(err, os.ErrExist) {
		return fmt.Errorf("%s already exists", specPath)
	} else if err != nil {
		return err
	}
	fmt.Fprintf(e.out, "  %s\n", project.SpecFile)
	if kept {
		fmt.Fprintf(e.out, "  kept the %s already there; perch schema -o %s refreshes it\n", schemaFile, schemaFile)
	} else {
		fmt.Fprintf(e.out, "  %s\n", schemaFile)
	}
	fmt.Fprint(e.out, "perch run to see it\n")
	return s.caught()
}

// hasSchema reports whether a schema is already at path, directly or through a
// link. Anything else there is an error, a file this user cannot read included: an
// editor could not read it, and init does not write over it.
func hasSchema(path string) (bool, error) {
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, fmt.Errorf("%s is a link that leads nowhere; remove it or restore what it names", path)
	}
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() {
		return false, fmt.Errorf("%s is in the way: not a file", path)
	}
	// Only now, since opening a pipe would block.
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	return true, f.Close()
}

// writeNew writes a file that must not be there yet. It appears at path only
// once it is whole, so that neither another program nor a retry after this one is
// cut short finds part of it, and a failure leaves none behind. It is staged
// beside path and then moved there, on a volume that cannot move without
// replacing by a second link to it, and on one with no links either by a plain
// rename once nothing is seen at path. There the directory's lock is what keeps
// another init from coming between the look and the rename: a program that is not
// perch could still lose a file it made in that instant, as could another init on
// a volume that has no locks. A staged copy that could not be deleted once the
// file is in place is only reported, to out.
func writeNew(path string, body []byte, out io.Writer) error {
	staged, err := files.Stage(filepath.Dir(path), ".perch-init-", body)
	if err != nil {
		return err
	}
	err = moveNew(staged, path)
	if errors.Is(err, errors.ErrUnsupported) {
		err = linkNew(staged, path)
		if err == nil {
			if err := os.Remove(staged); err != nil {
				fmt.Fprintf(out, "  a spare copy of %s is still at %s: %v\n", filepath.Base(path), staged, err)
			}
			return nil
		}
		if !errors.Is(err, os.ErrExist) {
			err = renameNew(staged, path)
		}
	}
	if err != nil {
		return errors.Join(err, os.Remove(staged))
	}
	return nil
}

// renameNew renames staged to path if nothing is there. It looks first, since a
// rename replaces.
func renameNew(staged, path string) error {
	if _, err := os.Lstat(path); err == nil {
		return &os.PathError{Op: "create", Path: path, Err: os.ErrExist}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return os.Rename(staged, path)
}

// moveNew is files.MoveNew and linkNew is os.Link, for a test to look on or take
// away.
var (
	moveNew = files.MoveNew
	linkNew = os.Link
)

// literalText writes s as a text: template that renders it unchanged: a {{ in it
// would otherwise open an expression.
func literalText(s string) string {
	return strings.ReplaceAll(s, "{{", `{{"{{"}}`)
}

// yamlScalar quotes a value only when it would not read back as the same string.
func yamlScalar(s string) string {
	var back any
	if yaml.Unmarshal([]byte("v: "+s), &struct{ V *any }{&back}) == nil && back == s {
		return s
	}
	return fmt.Sprintf("%q", s)
}
