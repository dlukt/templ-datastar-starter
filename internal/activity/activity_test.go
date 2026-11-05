package activity

import (
	"strings"
	"sync"
	"testing"
	"time"
)

func TestListOrdersNewestFirstThenID(t *testing.T) {
	s := New(frozenClock)
	got := ids(s.List(Filter{}).Items)
	want := []string{"act-006", "act-005", "act-004", "act-003", "act-002", "act-001"}
	if !equal(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
}

func TestListFiltersByQueryAndCategory(t *testing.T) {
	s := New(frozenClock)

	byQuery := s.List(Filter{Query: "  TOOLCHAIN "})
	if got := ids(byQuery.Items); !equal(got, []string{"act-002"}) {
		t.Fatalf("query ids = %v", got)
	}
	if byQuery.Query != "TOOLCHAIN" {
		t.Fatalf("preserved query = %q", byQuery.Query)
	}

	byBody := s.List(Filter{Query: "script"})
	if got := ids(byBody.Items); !equal(got, []string{"act-005"}) {
		t.Fatalf("body query ids = %v", got)
	}

	events := s.List(Filter{Category: "event"})
	if got := ids(events.Items); !equal(got, []string{"act-006", "act-003"}) {
		t.Fatalf("category ids = %v", got)
	}

	both := s.List(Filter{Query: "toolchain", Category: "note"})
	if len(both.Items) != 0 || !both.Known {
		t.Fatalf("combined = %+v", both)
	}

	unknown := s.List(Filter{Category: "nope"})
	if unknown.Known || len(unknown.Items) != 0 {
		t.Fatalf("unknown category = %+v", unknown)
	}
}

func TestGetStableID(t *testing.T) {
	s := New(frozenClock)
	got, ok := s.Get("act-002")
	if !ok || got.Title != "Pin the toolchain" || got.Category != CategoryTask {
		t.Fatalf("get = %+v ok=%v", got, ok)
	}
	if _, ok := s.Get("act-999"); ok {
		t.Fatal("missing id was found")
	}
	if _, ok := s.Get("../act-001"); ok {
		t.Fatal("unsafe id was found")
	}
}

func TestCreateUsesClockAndRejectsInvalid(t *testing.T) {
	s := New(frozenClock)
	before := len(s.List(Filter{}).Items)

	_, err := s.Create(CreateInput{Title: "  ", Body: "details", Category: "note"})
	if err == nil || err.Get("title") == "" {
		t.Fatalf("empty title err = %v", err)
	}
	_, err = s.Create(CreateInput{Title: "ok", Body: "", Category: "note"})
	if err == nil || err.Get("body") == "" {
		t.Fatalf("empty body err = %v", err)
	}
	_, err = s.Create(CreateInput{Title: "ok", Body: "details", Category: "nope"})
	if err == nil || err.Get("category") == "" {
		t.Fatalf("bad category err = %v", err)
	}
	_, err = s.Create(CreateInput{Title: strings.Repeat("a", 81), Body: "details", Category: "note"})
	if err == nil || err.Get("title") == "" {
		t.Fatalf("long title err = %v", err)
	}
	if got := len(s.List(Filter{}).Items); got != before {
		t.Fatalf("invalid create stored an activity: %d -> %d", before, got)
	}

	created, err := s.Create(CreateInput{
		Title:    "  New board item  ",
		Body:     "  kept details  ",
		Category: "task",
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID != "act-007" || created.Title != "New board item" || created.Body != "kept details" {
		t.Fatalf("created = %+v", created)
	}
	if !created.CreatedAt.Equal(frozenNow) {
		t.Fatalf("created at %s, want %s", created.CreatedAt, frozenNow)
	}
	if got := ids(s.List(Filter{}).Items); got[0] != "act-007" {
		t.Fatalf("new item not first: %v", got)
	}
}

func TestCreateNormalizesBrowserLineEndings(t *testing.T) {
	s := New(frozenClock)
	created, err := s.Create(CreateInput{
		Title:    "multiline",
		Body:     "line1\r\nline2\rline3",
		Category: "note",
	})
	if err != nil {
		t.Fatalf("browser line endings rejected: %v", err)
	}
	if created.Body != "line1\nline2\nline3" || strings.Contains(created.Body, "\r") {
		t.Fatalf("stored body = %q", created.Body)
	}
}

func TestCreateTieBreaksOnID(t *testing.T) {
	s := New(frozenClock)
	first, err := s.Create(CreateInput{Title: "first", Body: "one", Category: "note"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.Create(CreateInput{Title: "second", Body: "two", Category: "note"})
	if err != nil {
		t.Fatal(err)
	}
	if !first.CreatedAt.Equal(second.CreatedAt) {
		t.Fatal("clock was not frozen")
	}
	got := ids(s.List(Filter{}).Items)
	if got[0] != second.ID || got[1] != first.ID {
		t.Fatalf("tie order = %v, want %s then %s", got[:2], second.ID, first.ID)
	}
}

func TestCreateIDsAreUniqueUnderConcurrency(t *testing.T) {
	s := New(frozenClock)
	const n = 32
	var wg sync.WaitGroup
	idsCh := make(chan string, n)
	errCh := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			created, err := s.Create(CreateInput{Title: "race", Body: "race", Category: "event"})
			if err != nil {
				errCh <- err
				return
			}
			idsCh <- created.ID
		}()
	}
	wg.Wait()
	close(idsCh)
	close(errCh)
	for err := range errCh {
		t.Error(err)
	}
	seen := map[string]bool{}
	for id := range idsCh {
		if seen[id] {
			t.Fatalf("duplicate id %s", id)
		}
		seen[id] = true
	}
	if len(seen) != n {
		t.Fatalf("got %d ids, want %d", len(seen), n)
	}
}

func TestNewerTieUsesNumericID(t *testing.T) {
	later := Activity{ID: "act-1000", CreatedAt: frozenNow}
	earlier := Activity{ID: "act-999", CreatedAt: frozenNow}
	if !newer(later, earlier) {
		t.Fatal("act-1000 should sort ahead of act-999 when timestamps match")
	}
}

func frozenClock() time.Time { return frozenNow }

var frozenNow = time.Date(2030, 1, 2, 3, 4, 0, 0, time.UTC)

func ids(items []Activity) []string {
	out := make([]string, len(items))
	for i, item := range items {
		out[i] = item.ID
	}
	return out
}

func equal(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
