package task

import (
	"errors"
	"slices"
	"testing"
)

func newList(titles ...string) *List {
	l := &List{}
	for _, title := range titles {
		l.Add(title)
	}
	return l
}

func ids(tasks []Task) []int {
	out := []int{}
	for _, t := range tasks {
		out = append(out, t.ID)
	}
	return out
}

func TestAdd(t *testing.T) {
	tests := []struct {
		name      string
		list      *List
		title     string
		wantID    int
		wantTitle string
		wantErr   error
	}{
		{"first task gets ID 1", newList(), "Learn slices", 1, "Learn slices", nil},
		{"next task gets next ID", newList("a", "b"), "c", 3, "c", nil},
		{"title is trimmed", newList(), "  Finish Lab 8  ", 1, "Finish Lab 8", nil},
		{"empty title rejected", newList(), "", 0, "", ErrEmptyTitle},
		{"blank title rejected", newList(), "   ", 0, "", ErrEmptyTitle},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := len(tt.list.Tasks)
			got, err := tt.list.Add(tt.title)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Add(%q) error = %v, want %v", tt.title, err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if len(tt.list.Tasks) != before {
					t.Errorf("Add(%q) changed the list on error", tt.title)
				}
				return
			}
			if got.ID != tt.wantID || got.Title != tt.wantTitle || got.Done {
				t.Errorf("Add(%q) = %+v, want ID %d title %q not done", tt.title, got, tt.wantID, tt.wantTitle)
			}
			if len(tt.list.Tasks) != before+1 {
				t.Errorf("list has %d tasks, want %d", len(tt.list.Tasks), before+1)
			}
		})
	}
}

func TestAddDoesNotReuseDeletedIDs(t *testing.T) {
	l := newList("a", "b")
	if err := l.Delete(2); err != nil {
		t.Fatal(err)
	}
	got, err := l.Add("c")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != 3 {
		t.Errorf("ID after delete = %d, want 3", got.ID)
	}
}

func TestComplete(t *testing.T) {
	tests := []struct {
		name     string
		id       int
		wantErr  error
		wantDone []int
	}{
		{"completes existing task", 1, nil, []int{1}},
		{"completes last task", 2, nil, []int{2}},
		{"unknown ID", 99, ErrNotFound, []int{}},
		{"zero ID", 0, ErrNotFound, []int{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := newList("Learn slices", "Finish Lab 8")
			err := l.Complete(tt.id)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Complete(%d) error = %v, want %v", tt.id, err, tt.wantErr)
			}
			done, _ := l.Filter(FilterDone)
			if !slices.Equal(ids(done), tt.wantDone) {
				t.Errorf("done IDs = %v, want %v", ids(done), tt.wantDone)
			}
		})
	}
}

func TestDelete(t *testing.T) {
	tests := []struct {
		name    string
		id      int
		wantErr error
		wantIDs []int
	}{
		{"deletes first", 1, nil, []int{2, 3}},
		{"deletes middle", 2, nil, []int{1, 3}},
		{"deletes last", 3, nil, []int{1, 2}},
		{"unknown ID", 99, ErrNotFound, []int{1, 2, 3}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := newList("a", "b", "c")
			err := l.Delete(tt.id)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Delete(%d) error = %v, want %v", tt.id, err, tt.wantErr)
			}
			if !slices.Equal(ids(l.Tasks), tt.wantIDs) {
				t.Errorf("IDs = %v, want %v", ids(l.Tasks), tt.wantIDs)
			}
		})
	}
}

func TestFilter(t *testing.T) {
	l := newList("a", "b", "c")
	if err := l.Complete(2); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		filter  string
		wantIDs []int
		wantErr error
	}{
		{"all", FilterAll, []int{1, 2, 3}, nil},
		{"empty means all", "", []int{1, 2, 3}, nil},
		{"pending", FilterPending, []int{1, 3}, nil},
		{"done", FilterDone, []int{2}, nil},
		{"invalid", "bogus", nil, ErrInvalidFilter},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := l.Filter(tt.filter)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Filter(%q) error = %v, want %v", tt.filter, err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if !slices.Equal(ids(got), tt.wantIDs) {
				t.Errorf("Filter(%q) IDs = %v, want %v", tt.filter, ids(got), tt.wantIDs)
			}
		})
	}
}

func TestFilterOnEmptyList(t *testing.T) {
	got, err := (&List{}).Filter(FilterAll)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || len(got) != 0 {
		t.Errorf("Filter on empty list = %#v, want empty non-nil slice", got)
	}
}
