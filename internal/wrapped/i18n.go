// UI strings and locale formatting. Mirrors src/i18n.js and the Intl formatters in
// src/render/html.js, producing the same text as Node's ICU for en-US and ru-RU.
package wrapped

import (
	"math/big"
	"os"
	"strconv"
	"strings"
)

type pluralForms struct{ one, few, many, other string }

func pluralEN(n int, f pluralForms) string {
	if n == 1 {
		return f.one
	}
	return f.other
}

func pluralRU(n int, f pluralForms) string {
	m10, m100 := n%10, n%100
	switch {
	case m10 == 1 && m100 != 11:
		return f.one
	case m10 >= 2 && m10 <= 4 && (m100 < 12 || m100 > 14):
		return f.few
	default:
		return f.many
	}
}

// Strings is one language's UI text. Labels that take a count are functions.
type Strings struct {
	Lang           string
	commits        func(int) string
	people         func(int) string
	heroKicker     func(int) string
	heroLine       string
	heroTail       func(int) string
	numbersTitle   string
	statCommits    func(int) string
	statAuthors    func(int) string
	statAdded      func(int) string
	statDeleted    func(int) string
	statDays       func(int) string
	statFiles      func(int) string
	statMerges     func(int) string
	statNewcomers  func(int) string
	monthsTitle    string
	monthsPeak     func(string) string
	whenTitle      string
	whenPeak       func(string, string) string
	whenNight      func(string) string
	whenWeekend    func(string) string
	streakTitle    string
	streakDays     func(int) string
	streakRange    func(string, string) string
	busiestDay     string
	busiestCommits func(int) string
	peopleTitle    string
	peopleMore     func(int) string
	newcomersTitle string
	newcomersLead  func(int) string
	wordsTitle     string
	typesTitle     string
	filesTitle     string
	filesCommits   func(int) string
	langsTitle     string
	langsOther     string
	branchesTitle  string
	branchesTotal  func(int) string
	branchesActive string
	tags           func(int) string
	reposTitle     string
	bookendsTitle  string
	firstCommit    string
	lastCommit     string
	biggestCommit  string
	biggestLines   func(string) string
	outroTitle     func(int) string
	outroText      func(int) string
	generated      string
	prev, next     string
	slide          string
	fmt            *formatter
}

func fixed(s string) func(int) string { return func(int) string { return s } }
func itoa(n int) string               { return strconv.Itoa(n) }

func newEN() *Strings {
	t := &Strings{Lang: "en", fmt: newFormatter("en")}
	pl := func(one, other string) func(int) string {
		return func(n int) string { return pluralEN(n, pluralForms{one: one, other: other}) }
	}
	t.commits = pl("commit", "commits")
	t.people = pl("person", "people")
	t.heroKicker = func(y int) string { return itoa(y) + " wrapped" }
	t.heroLine = "this year we made"
	t.heroTail = func(n int) string { return t.commits(n) + "." }
	t.numbersTitle = "The year in numbers"
	t.statCommits = t.commits
	t.statAuthors = pl("contributor", "contributors")
	t.statAdded = fixed("lines added")
	t.statDeleted = fixed("lines removed")
	t.statDays = pl("active day", "active days")
	t.statFiles = fixed("files touched")
	t.statMerges = fixed("merges")
	t.statNewcomers = fixed("first-timers")
	t.monthsTitle = "How the year unfolded"
	t.monthsPeak = func(m string) string { return m + " was the busiest month." }
	t.whenTitle = "When the work happens"
	t.whenPeak = func(wd, h string) string { return "Peak time: " + wd + ", around " + h + "." }
	t.whenNight = func(p string) string { return p + " of commits landed between midnight and 5 am 🌙" }
	t.whenWeekend = func(p string) string { return p + " happened on weekends." }
	t.streakTitle = "Momentum"
	t.streakDays = pl("day streak", "day streak")
	t.streakRange = func(a, b string) string { return a + " – " + b }
	t.busiestDay = "busiest day"
	t.busiestCommits = func(n int) string { return itoa(n) + " " + t.commits(n) }
	t.peopleTitle = "Who made it happen"
	t.peopleMore = func(n int) string { return "+ " + itoa(n) + " more" }
	t.newcomersTitle = "Welcome aboard"
	t.newcomersLead = func(n int) string {
		return itoa(n) + " " + pluralEN(n, pluralForms{one: "person", other: "people"}) + " made their first commit here this year."
	}
	t.wordsTitle = "What we wrote in commit messages"
	t.typesTitle = "What kind of work it was"
	t.filesTitle = "The most-touched files"
	t.filesCommits = func(n int) string { return itoa(n) + " " + t.commits(n) }
	t.langsTitle = "Where the lines went"
	t.langsOther = "Other"
	t.branchesTitle = "Branches & releases"
	t.branchesTotal = pl("branch", "branches")
	t.branchesActive = "active this year"
	t.tags = pl("tag", "tags")
	t.reposTitle = "Repository by repository"
	t.bookendsTitle = "First and last"
	t.firstCommit = "First commit of the year"
	t.lastCommit = "Last commit of the year"
	t.biggestCommit = "Biggest commit"
	t.biggestLines = func(n string) string { return n + " lines changed" }
	t.outroTitle = func(y int) string { return "That’s a wrap on " + itoa(y) + "." }
	t.outroText = func(y int) string { return "Thank you for every commit. See you in " + itoa(y+1) + "!" }
	t.generated = "Made with git-wrapped"
	t.prev, t.next, t.slide = "Previous slide", "Next slide", "Slide"
	return t
}

func newRU() *Strings {
	t := &Strings{Lang: "ru", fmt: newFormatter("ru")}
	pl := func(one, few, many, other string) func(int) string {
		return func(n int) string { return pluralRU(n, pluralForms{one, few, many, other}) }
	}
	t.commits = pl("коммит", "коммита", "коммитов", "коммита")
	t.people = pl("человек", "человека", "человек", "человека")
	t.heroKicker = func(y int) string { return "Итоги " + itoa(y) }
	t.heroLine = "за этот год мы сделали"
	t.heroTail = func(n int) string { return t.commits(n) + "." }
	t.numbersTitle = "Год в цифрах"
	t.statCommits = t.commits
	t.statAuthors = pl("участник", "участника", "участников", "участника")
	t.statAdded = fixed("строк добавлено")
	t.statDeleted = fixed("строк удалено")
	t.statDays = pl("активный день", "активных дня", "активных дней", "активного дня")
	t.statFiles = fixed("файлов затронуто")
	t.statMerges = pl("мердж", "мерджа", "мерджей", "мерджа")
	t.statNewcomers = pl("новичок", "новичка", "новичков", "новичка")
	t.monthsTitle = "Как шёл год"
	t.monthsPeak = func(m string) string { return "Самый жаркий месяц — " + m + "." }
	t.whenTitle = "Когда мы работаем"
	t.whenPeak = func(wd, h string) string { return "Пик активности: " + wd + ", около " + h + "." }
	t.whenNight = func(p string) string {
		return p + " коммитов — между полуночью и пятью утра 🌙"
	}
	t.whenWeekend = func(p string) string { return p + " — на выходных." }
	t.streakTitle = "Разгон"
	t.streakDays = pl("день подряд", "дня подряд", "дней подряд", "дня подряд")
	t.streakRange = func(a, b string) string { return a + " — " + b }
	t.busiestDay = "самый насыщенный день"
	t.busiestCommits = func(n int) string { return itoa(n) + " " + t.commits(n) }
	t.peopleTitle = "Кто это сделал"
	t.peopleMore = func(n int) string { return "и ещё " + itoa(n) }
	t.newcomersTitle = "Добро пожаловать"
	t.newcomersLead = func(n int) string {
		return itoa(n) + " " + t.people(n) + " впервые закоммитили сюда в этом году."
	}
	t.wordsTitle = "Что мы писали в коммитах"
	t.typesTitle = "Какой была работа"
	t.filesTitle = "Файлы, которые трогали чаще всего"
	t.filesCommits = func(n int) string { return itoa(n) + " " + t.commits(n) }
	t.langsTitle = "Куда ушли строки"
	t.langsOther = "Другое"
	t.branchesTitle = "Ветки и релизы"
	t.branchesTotal = pl("ветка", "ветки", "веток", "ветки")
	t.branchesActive = "активных в этом году"
	t.tags = pl("тег", "тега", "тегов", "тега")
	t.reposTitle = "По репозиториям"
	t.bookendsTitle = "Первый и последний"
	t.firstCommit = "Первый коммит года"
	t.lastCommit = "Последний коммит года"
	t.biggestCommit = "Самый большой коммит"
	t.biggestLines = func(n string) string { return n + " строк изменено" }
	t.outroTitle = func(y int) string { return itoa(y) + " закоммичен!" }
	t.outroText = func(y int) string {
		return "Спасибо за каждый коммит. Увидимся в " + itoa(y+1) + "!"
	}
	t.generated = "Сделано с git-wrapped"
	t.prev, t.next, t.slide = "Предыдущий слайд", "Следующий слайд", "Слайд"
	return t
}

// Langs lists the supported languages, in the order --help and errors show them.
var Langs = []string{"en", "ru"}

func GetStrings(lang string) *Strings {
	if lang == "ru" {
		return newRU()
	}
	return newEN()
}

func DetectLang() string {
	l := os.Getenv("LC_ALL")
	if l == "" {
		l = os.Getenv("LC_MESSAGES")
	}
	if l == "" {
		l = os.Getenv("LANG")
	}
	if strings.HasPrefix(strings.ToLower(l), "ru") {
		return "ru"
	}
	return "en"
}

// ── formatting (matches Intl in Node for en-US / ru-RU) ─────────────────────

const nbsp = "\u00a0"

type formatter struct {
	group, decimal string
	pctSuffix      string
	compact        []string // thousand, million, billion, trillion
	monthsShort    []string
	monthsLong     []string
	monthsGenitive []string // for "4 марта"
	weekdaysShort  []string
	weekdaysLong   []string
	ru             bool
}

func newFormatter(lang string) *formatter {
	if lang == "ru" {
		return &formatter{
			group: nbsp, decimal: ",", pctSuffix: nbsp + "%", ru: true,
			compact:        []string{nbsp + "тыс.", nbsp + "млн", nbsp + "млрд", nbsp + "трлн"},
			monthsShort:    []string{"янв", "февр", "март", "апр", "май", "июнь", "июль", "авг", "сент", "окт", "нояб", "дек"},
			monthsLong:     []string{"январь", "февраль", "март", "апрель", "май", "июнь", "июль", "август", "сентябрь", "октябрь", "ноябрь", "декабрь"},
			monthsGenitive: []string{"января", "февраля", "марта", "апреля", "мая", "июня", "июля", "августа", "сентября", "октября", "ноября", "декабря"},
			weekdaysShort:  []string{"пн", "вт", "ср", "чт", "пт", "сб", "вс"},
			weekdaysLong:   []string{"понедельник", "вторник", "среда", "четверг", "пятница", "суббота", "воскресенье"},
		}
	}
	return &formatter{
		group: ",", decimal: ".", pctSuffix: "%",
		compact:       []string{"K", "M", "B", "T"},
		monthsShort:   []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
		monthsLong:    []string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
		weekdaysShort: []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"},
		weekdaysLong:  []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"},
	}
}

func (f *formatter) group3(digits string) string {
	if len(digits) <= 3 {
		return digits
	}
	var b strings.Builder
	head := len(digits) % 3
	if head > 0 {
		b.WriteString(digits[:head])
	}
	for i := head; i < len(digits); i += 3 {
		if b.Len() > 0 {
			b.WriteString(f.group)
		}
		b.WriteString(digits[i : i+3])
	}
	return b.String()
}

// n formats an integer with grouping, like Intl.NumberFormat(locale).format.
func (f *formatter) n(x int) string {
	if x < 0 {
		return "-" + f.group3(strconv.Itoa(-x))
	}
	return f.group3(strconv.Itoa(x))
}

// roundHalfUp rounds a non-negative rational to `digits` decimals (ICU's halfExpand),
// returning the integer part and the fractional digits.
func roundHalfUp(r *big.Rat, digits int) (string, string) {
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(digits)), nil)
	v := new(big.Rat).Mul(r, new(big.Rat).SetInt(scale))
	v.Add(v, big.NewRat(1, 2))
	q := new(big.Int).Quo(v.Num(), v.Denom())
	s := q.String()
	if digits == 0 {
		return s, ""
	}
	for len(s) <= digits {
		s = "0" + s
	}
	return s[:len(s)-digits], s[len(s)-digits:]
}

// decimalOf is the shortest decimal that round-trips x, which is what ICU formats.
func decimalOf(x float64) *big.Rat {
	r, _ := new(big.Rat).SetString(strconv.FormatFloat(x, 'g', -1, 64))
	return r
}

// big formats like the Node build: plain below 100 000, compact (123.5K) above.
func (f *formatter) big(x int) string {
	if x < 100000 {
		return f.n(x)
	}
	mags := []int64{1e3, 1e6, 1e9, 1e12}
	m := 0
	for m+1 < len(mags) && int64(x) >= mags[m+1] {
		m++
	}
	for {
		ip, fp := roundHalfUp(big.NewRat(int64(x), mags[m]), 1)
		if len(ip) >= 4 && m+1 < len(mags) {
			m++
			continue
		}
		s := ip
		if fp != "0" {
			s += f.decimal + fp
		}
		return s + f.compact[m]
	}
}

// pct formats a share like Intl percent with no decimals. A real but tiny share
// shows as "<1%" rather than "0%", and a near-whole one as ">99%".
func (f *formatter) pct(x float64) string {
	s := f.pctRaw(x)
	if x > 0 && s == f.pctRaw(0) {
		return "<" + f.pctRaw(0.01)
	}
	if x < 1 && s == f.pctRaw(1) {
		return ">" + f.pctRaw(0.99)
	}
	return s
}

func (f *formatter) pctRaw(x float64) string {
	r := decimalOf(x)
	r.Mul(r, big.NewRat(100, 1))
	ip, _ := roundHalfUp(r, 0)
	return ip + f.pctSuffix
}

// date formats "YYYY-MM-DD" as "March 4" / "4 марта".
func (f *formatter) date(iso string) string {
	if len(iso) < 10 {
		return iso
	}
	m, _ := strconv.Atoi(iso[5:7])
	d, _ := strconv.Atoi(iso[8:10])
	if m < 1 || m > 12 {
		return iso
	}
	if f.ru {
		return strconv.Itoa(d) + " " + f.monthsGenitive[m-1]
	}
	return f.monthsLong[m-1] + " " + strconv.Itoa(d)
}

func (f *formatter) month(m int) string     { return f.monthsShort[m] }
func (f *formatter) monthLong(m int) string { return f.monthsLong[m] }
func (f *formatter) wd(i int) string        { return f.weekdaysShort[i] }
func (f *formatter) wdLong(i int) string    { return f.weekdaysLong[i] }
func (f *formatter) hour(h int) string {
	s := strconv.Itoa(h)
	if len(s) < 2 {
		s = "0" + s
	}
	return s + ":00"
}
