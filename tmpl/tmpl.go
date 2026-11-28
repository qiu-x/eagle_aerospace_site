package tmpl

import "time"

type Lang string

const (
	LangPL Lang = "pl"
	LangEN Lang = "en"
)

// Navigation entry.
type NavItem struct {
	Label string
	Href  string
	Key   string
}

// Language toggle entry (in nav-bar).
type LangLink struct {
	Code   Lang
	Label  string
	Href   string
	Active bool
}

// Per-page <title> + <meta name="description">.
type PageMeta struct {
	Title    string
	MetaDesc string
}

// Shown at the top of a page (e.g. contact-form success).
type FlashMessage struct {
	Kind string // "success" | "error"
	Text string
}

// Shell payload every page receives.
type BasePageData struct {
	Lang         Lang
	Title        string
	MetaDesc     string
	ActiveNavKey string
	BodyClass    string
	HomeHref     string
	NavItems     []NavItem
	Strings      map[string]string
	LangLinks    []LangLink
	Flash        *FlashMessage
	ContactInfo  ContactInfoBlock
	Content      any
}

/*
 * Reusable component structs:
 */

// Link is a plain anchor: Href + visible label.
type Link struct {
	Href  string
	Label string
}

type MediaCard struct {
	Title   string
	Text    string
	ImgPath string
	Alt     string
}

// CatalogItem is one platform in the hangar.
// ID doubles as the HTML anchor (/pl/hangar#ID) and must be identical in PL and EN.
// Code is the legacy designation (e.g. EA-M2), shown small under the name.
// NewUntil drives the "new" badge; the zero value means "never new".
type CatalogItem struct {
	ID          string
	Name        string
	Code        string
	Description string
	ImgPath     string
	Alt         string
	NewUntil    time.Time
}

// CatalogFamily is a sub-group inside a platform class, with an optional intro line.
type CatalogFamily struct {
	ID    string
	Label string
	Intro string
	Items []CatalogItem
}

// CatalogGroup is a platform class. It lists either Items directly or Families.
type CatalogGroup struct {
	Label    string
	Intro    string
	Items    []CatalogItem
	Families []CatalogFamily
}

type ScenarioCard struct {
	Title     string
	Text      string
	ImgPath   string
	Alt       string
	Platforms []Link
}

type PartnerCard struct {
	Name     string
	LogoPath string
	Link     string
}

type TeamMember struct {
	Name    string
	Role    string
	Bio     string
	ImgPath string
	Alt     string
}

// NewsKind selects the localized category label ("news.kind.<kind>" in Strings).
type NewsKind string

const (
	NewsModule    NewsKind = "module"
	NewsProject   NewsKind = "project"
	NewsCompleted NewsKind = "completed"
)

// NewsEntry is one item on the news page. ID is the HTML anchor and must be
// identical in PL and EN. A zero NewUntil defaults to Date + newsNewWindow.
type NewsEntry struct {
	ID       string
	Date     time.Time
	Kind     NewsKind
	Title    string
	Text     string
	Link     Link
	NewUntil time.Time
}

// Program is a research/cooperation programme (EagleEDU, EagleAI, ...).
type Program struct {
	ID       string
	Name     string
	Partner  string
	Status   string
	Text     string
	NewUntil time.Time
}

// Project is a delivered deployment, field test or custom build.
type Project struct {
	ID       string
	Date     time.Time
	Kind     string
	Title    string
	Text     string
	Link     Link
	NewUntil time.Time
}

type ContactInfoBlock struct {
	Email   string
	Phone   string
	Address []string
	KRS     string
	NIP     string
	REGON   string
}

/*
 * Page-specific payloads:
 */
type HomeStat struct {
	Key   string
	Value string
}

type HomePageData struct {
	Tagline       string
	Heading       string
	Lead          string
	CTACatalog    string
	CTAContact    string
	Stats         []HomeStat
	Statement     string
	AreasEyebrow  string
	AreasHeading  string
	AreasLead     string
	Highlights    []MediaCard
	LatestEyebrow string
	LatestHeading string
	LatestCTA     string
	Latest        []NewsEntry // filled by finalize from News.Entries
	CTABandText   string
	CTABandLead   string
	CTABandButton string
}

type HangarPageData struct {
	Heading string
	Tagline string
	Lead    string
	Groups  []CatalogGroup
}

type ScenariosPageData struct {
	Heading   string
	Tagline   string
	Statement string
	Lead      string
	Scenarios []ScenarioCard
}

type NewsPageData struct {
	Heading   string
	Tagline   string
	Lead      string
	EmptyText string
	Entries   []NewsEntry // sorted newest first by finalize
}

type ProgramsPageData struct {
	Heading   string
	Tagline   string
	Lead      string
	Programs  []Program
	CTAText   string
	CTAButton string
}

// ProjectsPageData renders a concept view while Items is empty.
type ProjectsPageData struct {
	Heading        string
	Tagline        string
	Lead           string
	ConceptHeading string
	Concept        []MediaCard
	EmptyHeading   string
	EmptyText      string
	CTAButton      string
	Items          []Project // sorted newest first by finalize
}

type CrewPageData struct {
	Heading string
	Tagline string
	Lead    string
	Team    []TeamMember
}

// User-submitted contact form payload.
type ContactFormInput struct {
	Name    string
	Org     string
	Email   string
	Phone   string
	Topic   string
	Message string
}

// Localized chrome labels for the contact form.
type ContactLabels struct {
	HoneypotLabel    string
	Name             string
	Org              string
	Email            string
	Phone            string
	Topic            string
	Message          string
	TopicPlaceholder string
	Submit           string
	AsideTitle       string
	EmailLabel       string
	PhoneLabel       string
	AddressLabel     string
	CompanyLabel     string
}

type ContactPageData struct {
	Heading     string
	Tagline     string
	Lead        string
	Topics      []string
	Form        ContactFormInput
	FieldErrors map[string]string
	ContactInfo ContactInfoBlock
	Labels      ContactLabels
}
