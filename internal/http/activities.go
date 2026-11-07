package http

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dlukt/templ-datastar-starter/internal/activity"
	"github.com/dlukt/templ-datastar-starter/internal/datastar"
	"github.com/dlukt/templ-datastar-starter/internal/views/pages"
)

const maxFormBytes = 16 << 10

func (h *handler) listActivities(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Vary", "Datastar-Request")
	if datastar.IsRequest(r) {
		h.renderListStream(w, r)
		return
	}
	h.renderList(w, r, http.StatusOK, pages.CreateForm{})
}

func (h *handler) activityDetail(w http.ResponseWriter, r *http.Request) {
	item, ok := h.activities.Get(r.PathValue("id"))
	if !ok {
		h.renderMissing(w, r)
		return
	}
	card := activityCard(item)
	writeHTML(w, http.StatusOK)
	_ = pages.Activity(pages.DetailView{
		Title:       item.Title + " — Activities",
		Description: clip(item.Body, 160),
		Canonical:   h.canonical("/activities/" + item.ID),
		Theme:       themeClass(r),
		Next:        "/activities/" + item.ID,
		Item:        card,
	}).Render(r.Context(), w)
}

func (h *handler) createActivity(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Vary", "Datastar-Request")
	if !sameOrigin(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if datastar.IsRequest(r) && !datastar.FormContentType(r) {
		http.Error(w, "unsupported media type", http.StatusUnsupportedMediaType)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBytes)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	filter := filterFrom(r.URL.Query())
	form := pages.CreateForm{
		Title:    r.PostForm.Get("title"),
		Body:     r.PostForm.Get("body"),
		Category: r.PostForm.Get("category"),
	}
	created, verr := h.activities.Create(activity.CreateInput{
		Title:    form.Title,
		Body:     form.Body,
		Category: form.Category,
	})
	if verr != nil {
		form.TitleErr = verr.Get("title")
		form.BodyErr = verr.Get("body")
		form.CatErr = verr.Get("category")
		form.Invalid = true
		if datastar.IsRequest(r) {
			h.renderCreatePatch(w, r, form)
			return
		}
		h.renderList(w, r, http.StatusUnprocessableEntity, form)
		return
	}
	http.Redirect(w, r, createdLocation(filter, created.ID), http.StatusSeeOther)
}

func (h *handler) renderListStream(w http.ResponseWriter, r *http.Request) {
	// Signals are untrusted and are not the filter. A bad payload is a 400
	// that does not echo the payload.
	var ignored map[string]any
	if err := datastar.ParseSignals(r, &ignored); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	filter := filterFrom(r.URL.Query())
	snapshot := h.activities.List(filter.Domain())
	err := datastar.WriteSSE(w, r, []datastar.Element{
		{ID: "activity-results", Component: pages.ActivityResults(cards(snapshot.Items))},
		{ID: "activity-count", Component: pages.ActivityCount(countLabel(len(snapshot.Items)))},
		{ID: "filter-error", Component: pages.FilterError(filter.Category != "" && !snapshot.Known)},
	}, datastar.ListSignals{NavigationURL: filter.Path()})
	if err != nil {
		return
	}
}

func (h *handler) renderCreatePatch(w http.ResponseWriter, r *http.Request, form pages.CreateForm) {
	form.Action = filterFrom(r.URL.Query()).Path()
	form.Options = categoryOptions(form.Category, "Choose a category")
	// 200, not 422. The pinned client drops every non-200 body before it
	// reads Content-Type, so a 422 patch would never reach the form.
	if err := datastar.WritePatch(w, r, http.StatusOK, "create-activity", pages.CreateActivityForm(form)); err != nil {
		return
	}
}

func (h *handler) renderList(w http.ResponseWriter, r *http.Request, status int, form pages.CreateForm) {
	filter := filterFrom(r.URL.Query())
	snapshot := h.activities.List(filter.Domain())
	form.Action = filter.Path()
	form.Options = categoryOptions(form.Category, "Choose a category")
	var statusView pages.Status
	if status == http.StatusOK {
		if item, ok := h.activities.Get(r.URL.Query().Get("created")); ok {
			statusView = pages.Status{Show: true, Href: "/activities/" + item.ID, Title: item.Title}
		}
	}
	writeHTML(w, status)
	_ = pages.Activities(pages.ListView{
		Canonical:     h.canonicalQuery("/activities", filter.RawQuery()),
		Theme:         themeClass(r),
		Next:          filter.Path(),
		Query:         filter.Query,
		Category:      filter.Category,
		UnknownCat:    filter.Category != "" && !snapshot.Known,
		CountLabel:    countLabel(len(snapshot.Items)),
		Items:         cards(snapshot.Items),
		FilterOptions: categoryOptions(filter.Category, "All"),
		Form:          form,
		Status:        statusView,
	}).Render(r.Context(), w)
}

func (h *handler) renderMissing(w http.ResponseWriter, r *http.Request) {
	writeHTML(w, http.StatusNotFound)
	_ = pages.Missing(h.canonical("/activities"), themeClass(r)).Render(r.Context(), w)
}

func writeHTML(w http.ResponseWriter, status int) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(status)
}

func cards(items []activity.Activity) []pages.ActivityCard {
	out := make([]pages.ActivityCard, len(items))
	for i, item := range items {
		out[i] = activityCard(item)
	}
	return out
}

func activityCard(item activity.Activity) pages.ActivityCard {
	return pages.ActivityCard{
		ElementID:   "activity-" + item.ID,
		Href:        "/activities/" + item.ID,
		Title:       item.Title,
		Body:        item.Body,
		Category:    item.Category.Label(),
		Datetime:    item.CreatedAt.UTC().Format(time.RFC3339),
		DisplayTime: activity.FormatTime(item.CreatedAt),
	}
}

func categoryOptions(selected, blank string) []pages.Option {
	opts := []pages.Option{{
		Value:    "",
		Label:    blank,
		Selected: selected == "",
	}}
	known := selected == ""
	for _, category := range activity.Categories() {
		value := string(category)
		if value == selected {
			known = true
		}
		opts = append(opts, pages.Option{
			Value:    value,
			Label:    category.Label(),
			Selected: value == selected,
		})
	}
	if !known {
		opts = append(opts, pages.Option{Value: selected, Label: selected, Selected: true})
	}
	return opts
}

func countLabel(n int) string {
	if n == 1 {
		return "1 activity"
	}
	return fmt.Sprintf("%d activities", n)
}

func clip(s string, n int) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	count := 0
	for i := range s {
		if count == n {
			return s[:i] + "…"
		}
		count++
	}
	return s
}

// boardFilter is the shareable list query. It is not the create payload.
type boardFilter struct {
	Query    string
	Category string
}

func filterFrom(v url.Values) boardFilter {
	return boardFilter{
		Query:    strings.TrimSpace(v.Get("q")),
		Category: strings.TrimSpace(v.Get("category")),
	}
}

func (f boardFilter) Domain() activity.Filter {
	return activity.Filter{Query: f.Query, Category: f.Category}
}

func (f boardFilter) values() url.Values {
	v := url.Values{}
	if f.Query != "" {
		v.Set("q", f.Query)
	}
	if f.Category != "" {
		v.Set("category", f.Category)
	}
	return v
}

func (f boardFilter) RawQuery() string { return f.values().Encode() }

func (f boardFilter) Path() string {
	if enc := f.RawQuery(); enc != "" {
		return "/activities?" + enc
	}
	return "/activities"
}

func createdLocation(f boardFilter, id string) string {
	path := f.Path()
	joiner := "?"
	if strings.Contains(path, "?") {
		joiner = "&"
	}
	return path + joiner + "created=" + url.QueryEscape(id)
}

// safeNext keeps a theme redirect on this site's own pages.
func safeNext(raw string) string {
	if raw == "" || !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") || strings.ContainsAny(raw, "\\\r\n\t ") {
		return "/"
	}
	u, err := url.Parse(raw)
	if err != nil || u.IsAbs() || u.Host != "" || u.User != nil || strings.Contains(u.Path, "..") {
		return "/"
	}
	switch u.Path {
	case "/":
		return "/"
	case "/activities":
		return filterFrom(u.Query()).Path()
	default:
		id := strings.TrimPrefix(u.Path, "/activities/")
		if strings.HasPrefix(u.Path, "/activities/") && !strings.Contains(id, "/") && activity.ValidID(id) {
			return "/activities/" + id
		}
		return "/"
	}
}
