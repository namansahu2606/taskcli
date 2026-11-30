package store

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/namansahu2606/taskcli/task"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name      string
		content   *string
		wantTasks int
		wantErr   bool
	}{
		{"missing file means empty list", nil, 0, false},
		{"empty file means empty list", ptr(""), 0, false},
		{"valid file", ptr(`{"tasks":[{"id":1,"title":"Learn slices","done":false}],"next_id":2}`), 1, false},
		{"corrupt file", ptr(`{not json`), 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), ".taskcli.json")
			if tt.content != nil {
				if err := os.WriteFile(path, []byte(*tt.content), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			list, err := Load(path)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Load error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if list == nil {
				t.Fatal("Load returned nil list")
			}
			if len(list.Tasks) != tt.wantTasks {
				t.Errorf("got %d tasks, want %d", len(list.Tasks), tt.wantTasks)
			}
		})
	}
}

func TestLoadUnreadablePath(t *testing.T) {
	_, err := Load(t.TempDir())
	if err == nil {
		t.Fatal("Load of a directory: want error, got nil")
	}
}

func TestSaveThenLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".taskcli.json")

	want := &task.List{}
	want.Add("Learn slices")
	want.Add("Finish Lab 8")
	if err := want.Complete(1); err != nil {
		t.Fatal(err)
	}

	if err := Save(path, want); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("round trip mismatch:\n got  %+v\n want %+v", got, want)
	}

	next, err := got.Add("Third")
	if err != nil {
		t.Fatal(err)
	}
	if next.ID != 3 {
		t.Errorf("next ID after reload = %d, want 3", next.ID)
	}
}

func TestSaveOverwritesAndLeavesNoTempFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".taskcli.json")

	first := &task.List{}
	first.Add("old")
	if err := Save(path, first); err != nil {
		t.Fatal(err)
	}
	second := &task.List{}
	second.Add("new")
	if err := Save(path, second); err != nil {
		t.Fatal(err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Tasks) != 1 || got.Tasks[0].Title != "new" {
		t.Errorf("got %+v, want only the task \"new\"", got.Tasks)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		names := []string{}
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Errorf("directory has %v, want only .taskcli.json", names)
	}
}

func TestSaveToMissingDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "no-such-dir", ".taskcli.json")
	if err := Save(path, &task.List{}); err == nil {
		t.Fatal("Save into missing directory: want error, got nil")
	}
}

func TestDefaultPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	got, err := DefaultPath()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, ".taskcli.json")
	if got != want {
		t.Errorf("DefaultPath() = %q, want %q", got, want)
	}
	if !strings.HasSuffix(got, ".taskcli.json") {
		t.Errorf("DefaultPath() = %q, want it to end in .taskcli.json", got)
	}
}

func ptr(s string) *string {
	return &s
}
