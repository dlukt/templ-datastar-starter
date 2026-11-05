package activity

import "time"

// seed is the shared Activity Board fixture.
// The HTMX starter does not have this data yet. Copy these ids, titles,
// categories, bodies, and timestamps. Identity with that repo is unverified.
// File order is oldest first. List sorts newest first and does not trust this order.
var seed = []Activity{
	{
		ID:        "act-001",
		Title:     "Kickoff notes",
		Body:      "Agree the board is server-rendered and has stable detail URLs.",
		Category:  CategoryNote,
		CreatedAt: time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC),
	},
	{
		ID:        "act-002",
		Title:     "Pin the toolchain",
		Body:      "Record the Go and templ versions before adding routes.",
		Category:  CategoryTask,
		CreatedAt: time.Date(2026, 11, 2, 10, 30, 0, 0, time.UTC),
	},
	{
		ID:        "act-003",
		Title:     "Design review",
		Body:      "Walk the no-JS filter and create flow with the shared tokens.",
		Category:  CategoryEvent,
		CreatedAt: time.Date(2026, 11, 3, 14, 15, 0, 0, time.UTC),
	},
	{
		ID:        "act-004",
		Title:     "Filter copy",
		Body:      "Search matches the title and the details, not a client-side list.",
		Category:  CategoryNote,
		CreatedAt: time.Date(2026, 11, 4, 8, 0, 0, 0, time.UTC),
	},
	{
		ID:        "act-005",
		Title:     "Escape hatch",
		Body:      `Compare <script>alert("x")</script> & quotes.`,
		Category:  CategoryTask,
		CreatedAt: time.Date(2026, 11, 4, 16, 45, 0, 0, time.UTC),
	},
	{
		ID:        "act-006",
		Title:     "Ship the board",
		Body:      "The list, detail, and create form work from normal links and forms.",
		Category:  CategoryEvent,
		CreatedAt: time.Date(2026, 11, 5, 9, 0, 0, 0, time.UTC),
	},
}
