package pages

// ActivityCard is one server-rendered activity.
// Later Datastar patches can reuse this view model. It is not a client store.
type ActivityCard struct {
	ElementID   string
	Href        string
	Title       string
	Body        string
	Category    string
	Datetime    string
	DisplayTime string
}

// Option is one select option.
type Option struct {
	Value    string
	Label    string
	Selected bool
}

// CreateForm is the no-JS create form, including preserved input and field errors.
type CreateForm struct {
	Action   string
	Title    string
	Body     string
	Category string
	TitleErr string
	BodyErr  string
	CatErr   string
	Invalid  bool
	Options  []Option
}

// Status is the acknowledgment after a successful create redirect.
type Status struct {
	Show  bool
	Href  string
	Title string
}

// ListView is the full activities document.
type ListView struct {
	Canonical     string
	Theme         string
	Next          string
	Query         string
	Category      string
	UnknownCat    bool
	CountLabel    string
	Items         []ActivityCard
	FilterOptions []Option
	Form          CreateForm
	Status        Status
}

// DetailView is the full activity document.
type DetailView struct {
	Title       string
	Description string
	Canonical   string
	Theme       string
	Next        string
	Item        ActivityCard
}
