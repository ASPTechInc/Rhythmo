// Rhythmo — Build better habits with rhythm
// https://github.com/ASPTechInc/Rhythmo
//
// See LICENSE for copyright details.

package cmd

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/ASPTechInc/Rhythmo/cli/api"
	"github.com/ASPTechInc/Rhythmo/cli/db"
	"github.com/ASPTechInc/Rhythmo/cli/model"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// TestMain keeps the tests away from the settings of the person running them.
func TestMain(m *testing.M) {
	folder, err := os.MkdirTemp("", "rhythmo-test-")
	if err != nil {
		panic(err)
	}
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		os.Setenv(name, folder)
	}
	code := m.Run()
	os.RemoveAll(folder)
	os.Exit(code)
}

// fakeStore remembers what the commands ask for.
type fakeStore struct {
	habits   []model.Habit
	err      error
	added    model.Habit
	changes  map[string]string
	doneOn   string
	deleted  int
	imported model.Backup
}

func (s *fakeStore) Habits() ([]model.Habit, error) { return s.habits, s.err }
func (s *fakeStore) Add(h model.Habit) (model.Habit, error) {
	s.added = h
	h.ID = 7
	return h, s.err
}
func (s *fakeStore) Update(id int, changes map[string]string) (model.Habit, error) {
	s.changes = changes
	return model.Habit{ID: id, Name: "Read"}, s.err
}
func (s *fakeStore) MarkDone(id int, date time.Time) (model.Habit, error) {
	s.doneOn = date.Format(time.DateOnly)
	return model.Habit{ID: id, Name: "Read", Streak: 2}, s.err
}
func (s *fakeStore) Delete(id int) error {
	s.deleted = id
	return s.err
}
func (s *fakeStore) Import(b model.Backup) (model.ImportResult, error) {
	s.imported = b
	return model.ImportResult{Imported: len(b.Habits)}, s.err
}

// run executes a command line with a fake store and returns what it prints.
func run(t *testing.T, s *fakeStore, args ...string) (string, error) {
	t.Helper()
	original := openStore
	openStore = func() store { return s }
	defer func() { openStore = original }()

	// Cobra keeps flag values between runs
	for _, c := range rootCmd.Commands() {
		c.Flags().VisitAll(func(f *pflag.Flag) {
			_ = f.Value.Set(f.DefValue)
			f.Changed = false
		})
	}

	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&out)
	rootCmd.SetArgs(args)
	err := rootCmd.Execute()
	return out.String(), err
}

func TestList(t *testing.T) {
	out, err := run(t, &fakeStore{habits: []model.Habit{
		{ID: 1, Name: "Read", Frequency: "weekly", Streak: 3, Done: true},
		{ID: 2, Name: "Run", Frequency: "daily"},
	}}, "list")
	want := "[x] [1] Read (Streak: 3 weeks)\n[ ] [2] Run (Streak: 0 days)\n"
	if err != nil || out != want {
		t.Errorf("got %q, %v; want %q", out, err, want)
	}

	if out, _ := run(t, &fakeStore{}, "list"); !strings.Contains(out, "No habits found") {
		t.Errorf("empty list: got %q", out)
	}
}

func TestAdd(t *testing.T) {
	s := &fakeStore{}
	out, err := run(t, s, "add", " Read ", "-f", "Weekly", "-c", "learning", "-s", "01-10-2025", "-r", "09:00")
	want := model.Habit{Name: "Read", Frequency: "weekly", Category: "learning", StartDate: "2025-10-01",
		Reminder: "09:00", Status: "active"}
	if err != nil || s.added != want || !strings.Contains(out, "Added [7] Read") {
		t.Errorf("added %+v, printed %q, %v", s.added, out, err)
	}

	for _, args := range [][]string{
		{"add"}, {"add", ""}, {"add", "Read", "-f", "hourly"}, {"add", "Read", "-s", "soon"},
	} {
		s := &fakeStore{}
		if _, err := run(t, s, args...); err == nil || s.added.Name != "" {
			t.Errorf("%q should be refused", args)
		}
	}
}

func TestEdit(t *testing.T) {
	s := &fakeStore{}
	_, err := run(t, s, "edit", "3", "--status", "PAUSED", "--category", "", "-e", "31-12-2026")
	want := map[string]string{"status": "paused", "category": "", "endDate": "2026-12-31"}
	if err != nil || !reflect.DeepEqual(s.changes, want) {
		t.Errorf("changes = %v, %v; want %v", s.changes, err, want)
	}
}

func TestEditRefusesBadInput(t *testing.T) {
	for _, args := range [][]string{{"edit", "x", "-n", "A"}, {"edit", "3", "-n", " "}, {"edit", "3", "-e", "soon"}} {
		s := &fakeStore{}
		if _, err := run(t, s, args...); err == nil || s.changes != nil {
			t.Errorf("%q should be refused", args)
		}
	}
}

func TestDone(t *testing.T) {
	s := &fakeStore{}
	out, err := run(t, s, "done", "1", "--date", "29-12-2026")
	if err != nil || s.doneOn != "2026-12-29" || !strings.Contains(out, "done on 29-12-2026 (Streak: 2 days)") {
		t.Errorf("done on %s, printed %q, %v", s.doneOn, out, err)
	}
	if _, err := run(t, s, "done", "1"); err != nil || s.doneOn != time.Now().Format(time.DateOnly) {
		t.Errorf("without a date: done on %s, %v", s.doneOn, err)
	}
}

func TestDeleteAndSync(t *testing.T) {
	s := &fakeStore{}
	if _, err := run(t, s, "delete", "4"); err != nil || s.deleted != 4 {
		t.Errorf("deleted %d, %v", s.deleted, err)
	}
	if out, err := run(t, s, "sync"); err != nil || !strings.Contains(out, "Connected") {
		t.Errorf("sync printed %q, %v", out, err)
	}
}

func TestStoreErrorsAreReported(t *testing.T) {
	for _, args := range [][]string{
		{"list"}, {"sync"}, {"export", "--plain"}, {"add", "Read"}, {"edit", "1", "-n", "A"}, {"done", "1"}, {"delete", "1"},
	} {
		if out, err := run(t, &fakeStore{err: errors.New("no connection")}, args...); err == nil || !strings.Contains(out, "no connection") {
			t.Errorf("%q printed %q, %v", args, out, err)
		}
	}
}

func TestExportThenImport(t *testing.T) {
	file := filepath.Join(t.TempDir(), "habits.json")
	habits := []model.Habit{{ID: 1, Name: "Read", Frequency: "weekly", Streak: 3, LastDone: "2026-12-29"}}

	if _, err := run(t, &fakeStore{habits: habits}, "export", "--plain", file); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(file); err != nil || info.Mode().Perm()&0o077 != 0 {
		t.Errorf("other users can read the backup: %v, %v", info.Mode(), err)
	}
	if _, err := run(t, &fakeStore{}, "export", "--plain", file); err == nil {
		t.Error("export should not overwrite a file")
	}

	s := &fakeStore{}
	out, err := run(t, s, "import", file)
	if err != nil || !reflect.DeepEqual(s.imported.Habits, habits) || !strings.Contains(out, "Imported 1 habit, skipped 0") {
		t.Errorf("imported %+v, printed %q, %v", s.imported.Habits, out, err)
	}
}

func TestOpenStore(t *testing.T) {
	flag := rootCmd.PersistentFlags().Lookup("api")
	flag.Changed = false
	t.Setenv("API_URL", "")
	if _, ok := openStore().(db.Store); !ok {
		t.Error("an empty API_URL should use the database")
	}
	t.Setenv("API_URL", "http://a")
	if got := openStore(); got != (api.Client{BaseURL: "http://a"}) {
		t.Errorf("API_URL: got %v", got)
	}
	defer func() { flag.Changed = false }()
	_ = rootCmd.PersistentFlags().Set("api", "http://b")
	if got := openStore(); got != (api.Client{BaseURL: "http://b"}) {
		t.Errorf("--api should win over API_URL: got %v", got)
	}
}

func TestFilesThatCannotBeUsed(t *testing.T) {
	folder := t.TempDir()
	other := filepath.Join(folder, "other.json")
	if err := os.WriteFile(other, []byte(`{"name": "not a backup"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s := &fakeStore{}
	for _, args := range [][]string{
		{"export", "--plain", filepath.Join(folder, "missing", "habits.json")},
		{"import", filepath.Join(folder, "missing.json")},
		{"import", other},
		{"done", "1", "--date", "tomorrow"},
	} {
		if out, err := run(t, s, args...); err == nil {
			t.Errorf("%v should fail, but printed %q", args, out)
		}
	}
	if s.imported.Habits != nil || s.doneOn != "" {
		t.Errorf("something was saved: %+v", s)
	}
}

func TestExportIsPrivate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "habits.json")
	out, err := run(t, &fakeStore{habits: []model.Habit{{ID: 1, Name: "Read"}}}, "export", "--plain", path)
	if err != nil || !strings.Contains(out, "Exported 1 habit to") {
		t.Errorf("got %q, %v", out, err)
	}
	if info, err := os.Stat(path); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("the backup can be read by others: %v, %v", info, err)
	}
}

func TestExecute(t *testing.T) {
	rootCmd.SetArgs([]string{"list", "unexpected"})
	rootCmd.SetErr(io.Discard)
	if err := Execute(); err == nil {
		t.Error("an argument that list does not take should fail")
	}
}

func TestEncryptedBackup(t *testing.T) {
	// answers replies to the password questions in order
	answers := func(list ...string) {
		readPassword = func(*cobra.Command, string) (string, error) {
			if len(list) == 0 {
				return "", errors.New("a password is needed")
			}
			answer := list[0]
			list = list[1:]
			return answer, nil
		}
	}
	original := readPassword
	defer func() { readPassword = original }()
	t.Setenv(passwordVariable, "")

	folder := t.TempDir()
	file := filepath.Join(folder, "habits.json")
	s := &fakeStore{habits: []model.Habit{{ID: 1, Name: "Read"}}}
	for _, list := range [][]string{{}, {"short", "short"}, {"long enough", "long enoug"}} {
		answers(list...)
		if _, err := run(t, s, "export", file); err == nil {
			t.Errorf("passwords %q should be refused", list)
		}
	}

	answers("long enough", "long enough")
	if out, err := run(t, s, "export", file); err != nil || !strings.Contains(out, "(encrypted)") {
		t.Fatalf("got %q, %v", out, err)
	}
	if data, _ := os.ReadFile(file); bytes.Contains(data, []byte("Read")) {
		t.Error("the file is not encrypted")
	}

	answers("wrong password")
	if _, err := run(t, s, "import", file); err == nil || s.imported.Habits != nil {
		t.Errorf("a wrong password imported %+v, %v", s.imported, err)
	}
	t.Setenv(passwordVariable, "long enough") // As a script would
	if _, err := run(t, s, "import", file); err != nil || len(s.imported.Habits) != 1 || s.imported.Habits[0].Name != "Read" {
		t.Errorf("imported %+v, %v", s.imported, err)
	}
	if out, err := run(t, s, "export", filepath.Join(folder, "script.json")); err != nil || !strings.Contains(out, "(encrypted)") {
		t.Errorf("got %q, %v", out, err)
	}
}

func TestPasswordNeedsATerminal(t *testing.T) {
	t.Setenv(passwordVariable, "")
	input, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	original := os.Stdin
	os.Stdin = input
	defer func() { os.Stdin = original }()
	if _, err := run(t, &fakeStore{}, "export"); err == nil || !strings.Contains(err.Error(), "--plain") {
		t.Errorf("got %v, want an explanation", err)
	}
}
