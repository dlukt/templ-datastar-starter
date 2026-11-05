package activity

import (
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	maxTitle = 80
	maxBody  = 500
)

// Category is a closed set. The HTMX starter copies these values.
type Category string

const (
	CategoryNote  Category = "note"
	CategoryTask  Category = "task"
	CategoryEvent Category = "event"
)

// Categories is the create-form order.
func Categories() []Category {
	return []Category{CategoryNote, CategoryTask, CategoryEvent}
}

// Label is the visible name. Unknown values are returned unchanged.
func (c Category) Label() string {
	switch c {
	case CategoryNote:
		return "Note"
	case CategoryTask:
		return "Task"
	case CategoryEvent:
		return "Event"
	default:
		return string(c)
	}
}

// Activity is one board entry. CreatedAt is absolute UTC.
type Activity struct {
	ID        string
	Title     string
	Body      string
	Category  Category
	CreatedAt time.Time
}

// Filter is the canonical list query. Category is the raw value.
type Filter struct {
	Query    string
	Category string
}

// ListResult is one snapshot. Items is empty when Category is unknown.
type ListResult struct {
	Items    []Activity
	Query    string
	Category string
	Known    bool
}

// CreateInput is untrusted form input. The service trims before storing.
type CreateInput struct {
	Title    string
	Body     string
	Category string
}

// FieldError is one rejected field.
type FieldError struct {
	Field   string
	Message string
}

// ValidationError means nothing was stored.
type ValidationError struct {
	Fields []FieldError
}

func (e *ValidationError) Error() string {
	if e == nil || len(e.Fields) == 0 {
		return "validation failed"
	}
	return e.Fields[0].Message
}

// Get returns the message for field, or empty.
func (e *ValidationError) Get(field string) string {
	if e == nil {
		return ""
	}
	for _, f := range e.Fields {
		if f.Field == field {
			return f.Message
		}
	}
	return ""
}

// ValidID reports whether id is a stable activity id.
func ValidID(id string) bool {
	rest, ok := strings.CutPrefix(id, "act-")
	if !ok || len(rest) < 3 {
		return false
	}
	for _, r := range rest {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// FormatTime is the no-JS timestamp. It is not a relative label.
func FormatTime(t time.Time) string {
	return t.UTC().Format("2 Jan 2006, 15:04 UTC")
}

// Service is the in-memory board. It is safe for concurrent use.
// Data is process-local and is not persisted.
type Service struct {
	mu    sync.Mutex
	now   func() time.Time
	items []Activity
	next  int
}

// New returns a service seeded with the shared fixtures.
// now may be nil; that uses the system clock. Times are stored in UTC.
func New(now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	items := make([]Activity, len(seed))
	copy(items, seed)
	return &Service{now: now, items: items, next: len(seed) + 1}
}

// Fixtures returns a copy of the shared seed, oldest first.
// The HTMX starter does not have this data yet. Copy this set.
// Identity with that repo is unverified.
func Fixtures() []Activity {
	out := make([]Activity, len(seed))
	copy(out, seed)
	return out
}

// List returns matches in newest-first order, then descending id.
func (s *Service) List(f Filter) ListResult {
	query := strings.TrimSpace(f.Query)
	category := strings.TrimSpace(f.Category)
	known := category == "" || knownCategory(category)
	result := ListResult{Query: query, Category: category, Known: known}
	if !known {
		return result
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	matched := make([]Activity, 0, len(s.items))
	for _, item := range s.items {
		if matches(item, query, category) {
			matched = append(matched, item)
		}
	}
	sortNewest(matched)
	result.Items = matched
	return result
}

// Get returns a copy by stable id.
func (s *Service) Get(id string) (Activity, bool) {
	if !ValidID(id) {
		return Activity{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, item := range s.items {
		if item.ID == id {
			return item, true
		}
	}
	return Activity{}, false
}

// Create validates, then stores one activity. On error nothing is stored.
func (s *Service) Create(in CreateInput) (Activity, *ValidationError) {
	title := strings.TrimSpace(in.Title)
	// Browsers submit textarea newlines as CRLF. Store LF so a normal
	// multiline entry is not rejected as a control character.
	body := normalizeNewlines(strings.TrimSpace(in.Body))
	category := strings.TrimSpace(in.Category)
	if err := validate(title, body, category); err != nil {
		return Activity{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	created := Activity{
		ID:        formatID(s.next),
		Title:     title,
		Body:      body,
		Category:  Category(category),
		CreatedAt: s.now().UTC(),
	}
	s.next++
	s.items = append(s.items, created)
	return created, nil
}

func validate(title, body, category string) *ValidationError {
	var fields []FieldError
	switch {
	case title == "":
		fields = append(fields, FieldError{Field: "title", Message: "Title is required."})
	case utf8.RuneCountInString(title) > maxTitle:
		fields = append(fields, FieldError{Field: "title", Message: "Title must be 80 characters or fewer."})
	case hasControl(title):
		fields = append(fields, FieldError{Field: "title", Message: "Title cannot contain control characters."})
	}
	switch {
	case body == "":
		fields = append(fields, FieldError{Field: "body", Message: "Details are required."})
	case utf8.RuneCountInString(body) > maxBody:
		fields = append(fields, FieldError{Field: "body", Message: "Details must be 500 characters or fewer."})
	case hasControlExceptNewline(body):
		fields = append(fields, FieldError{Field: "body", Message: "Details cannot contain control characters."})
	}
	if !knownCategory(category) {
		fields = append(fields, FieldError{Field: "category", Message: "Choose a category."})
	}
	if len(fields) == 0 {
		return nil
	}
	return &ValidationError{Fields: fields}
}

func knownCategory(v string) bool {
	switch Category(v) {
	case CategoryNote, CategoryTask, CategoryEvent:
		return true
	default:
		return false
	}
}

func matches(item Activity, query, category string) bool {
	if category != "" && string(item.Category) != category {
		return false
	}
	if query == "" {
		return true
	}
	q := strings.ToLower(query)
	return strings.Contains(strings.ToLower(item.Title), q) || strings.Contains(strings.ToLower(item.Body), q)
}

func sortNewest(items []Activity) {
	// Insertion sort keeps the implementation obvious at this size.
	for i := 1; i < len(items); i++ {
		item := items[i]
		j := i
		for j > 0 && newer(item, items[j-1]) {
			items[j] = items[j-1]
			j--
		}
		items[j] = item
	}
}

func newer(a, b Activity) bool {
	if !a.CreatedAt.Equal(b.CreatedAt) {
		return a.CreatedAt.After(b.CreatedAt)
	}
	an, aok := idNumber(a.ID)
	bn, bok := idNumber(b.ID)
	if aok && bok && an != bn {
		return an > bn
	}
	return a.ID > b.ID
}

func idNumber(id string) (int, bool) {
	rest, ok := strings.CutPrefix(id, "act-")
	if !ok || rest == "" {
		return 0, false
	}
	n := 0
	for _, r := range rest {
		if r < '0' || r > '9' {
			return 0, false
		}
		n = n*10 + int(r-'0')
	}
	return n, true
}

func formatID(n int) string {
	if n < 0 {
		n = 0
	}
	digits := []byte{'0', '0', '0'}
	v := n
	for i := len(digits) - 1; i >= 0; i-- {
		digits[i] = byte('0' + v%10)
		v /= 10
	}
	if v > 0 {
		extra := make([]byte, 0, 2)
		for v > 0 {
			extra = append([]byte{byte('0' + v%10)}, extra...)
			v /= 10
		}
		digits = append(extra, digits...)
	}
	return "act-" + string(digits)
}

func normalizeNewlines(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

func hasControl(s string) bool {
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

func hasControlExceptNewline(s string) bool {
	for _, r := range s {
		if r == '\n' || r == '\t' {
			continue
		}
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}
