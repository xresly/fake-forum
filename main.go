// fakeforum is a tiny single-binary "private forum" facade: a login wall
// with realistic form behaviour that never authenticates anyone.
// Registration always fails on the invite code; login always fails with
// a generic error. Standard library only; templates and CSS embedded.
//
// It never logs submitted form values (only method/path/status), rate
// limits POSTs per IP, and keeps no state besides decorative cookies.
package main

import (
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"flag"
	"fmt"
	"html/template"
	"log"
	"math"
	mathrand "math/rand/v2"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

//go:embed templates static
var assets embed.FS

type config struct {
	addr    string
	name    string
	lang    string
	accent  string
	icondir string
}

type pageData struct {
	Lang    string
	Name    string
	Title   string
	Accent  string
	Year    int
	S       uiStrings
	CSRF    string
	Flash   string
	Error   string
	Members string
	Posts   string
	Online  string

	Username string
	Email    string
	Invite   string
	Agree    bool
	Sent     bool

	TermsBody   template.HTML
	PrivacyBody template.HTML

	ErrUsername  string
	ErrEmail     string
	ErrPassword  string
	ErrPassword2 string
	ErrInvite    string
	ErrAgree     string
}

var (
	cfg   config
	strs  uiStrings
	pages map[string]*template.Template
)

func loadTemplates() error {
	pages = make(map[string]*template.Template)
	for _, p := range []string{"login", "register", "forgot", "error", "terms"} {
		t, err := template.ParseFS(assets, "templates/base.html", "templates/"+p+".html")
		if err != nil {
			return err
		}
		pages[p] = t
	}
	return nil
}

func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return fmt.Sprintf("%x", b)
}

func fakeDelay() {
	d := 400 + mathrand.IntN(500)
	time.Sleep(time.Duration(d) * time.Millisecond)
}

func dailyStats() (members, posts, online string) {
	now := time.Now()
	seed := int64(now.Year()*10000 + int(now.Month())*100 + now.Day())
	r := mathrand.New(mathrand.NewPCG(uint64(seed), uint64(seed>>3+7)))
	m := 800 + r.IntN(600)
	p := m*8 + r.IntN(900)
	o := 3 + r.IntN(24)
	return fmt.Sprint(m), fmt.Sprint(p), fmt.Sprint(o)
}

func commafy(s string) string {
	n := len(s)
	if n <= 3 {
		return s
	}
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (n-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	return b.String()
}

// --- rate limiter: token bucket per IP, POST only ---

type bucket struct {
	tokens float64
	last   time.Time
}

type limiter struct {
	mu sync.Mutex
	m  map[string]*bucket
}

var postLimiter = &limiter{m: make(map[string]*bucket)}

func (l *limiter) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	b, ok := l.m[ip]
	if !ok {
		l.m[ip] = &bucket{tokens: 4, last: now}
		return true
	}
	b.tokens = math.Min(5, b.tokens+now.Sub(b.last).Seconds()/6.0)
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	// Behind the local nginx/Caddy reverse proxies the peer is loopback;
	// only then trust the forwarded client address for rate limiting.
	if host == "127.0.0.1" || host == "::1" {
		if x := strings.TrimSpace(r.Header.Get("X-Real-IP")); x != "" {
			return x
		}
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			return strings.TrimSpace(strings.Split(xff, ",")[0])
		}
	}
	return host
}

// --- cookies / csrf ---

func ensureCookies(w http.ResponseWriter, r *http.Request) (csrf string) {
	if _, err := r.Cookie("bbsession"); err != nil {
		http.SetCookie(w, &http.Cookie{
			Name: "bbsession", Value: randHex(24), Path: "/",
			HttpOnly: true, SameSite: http.SameSiteLaxMode,
			MaxAge: 86400 * 30,
		})
	}
	if c, err := r.Cookie("bbcsrf"); err == nil && len(c.Value) >= 32 {
		return c.Value
	}
	csrf = randHex(24)
	http.SetCookie(w, &http.Cookie{
		Name: "bbcsrf", Value: csrf, Path: "/",
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
	return csrf
}

func checkCSRF(r *http.Request) bool {
	c, err := r.Cookie("bbcsrf")
	if err != nil {
		return false
	}
	got := r.FormValue("csrf")
	return len(got) == len(c.Value) &&
		subtle.ConstantTimeCompare([]byte(got), []byte(c.Value)) == 1
}

// --- rendering ---

func render(w http.ResponseWriter, status int, page string, d *pageData) {
	d.Lang = cfg.lang
	d.Name = cfg.name
	d.Accent = cfg.accent
	d.Year = time.Now().Year()
	d.S = strs
	if d.Title == "" {
		d.Title = d.Name
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := pages[page].ExecuteTemplate(w, "base", d); err != nil {
		log.Printf("render %s: %v", page, err)
	}
}

func baseData(r *http.Request) *pageData {
	m, p, o := dailyStats()
	return &pageData{Members: commafy(m), Posts: commafy(p), Online: o}
}

// --- handlers ---

func loginPage(w http.ResponseWriter, r *http.Request, d *pageData) {
	d.CSRF = ensureCookies(w, r)
	if r.URL.Query().Get("next") != "" && d.Flash == "" {
		d.Flash = strs.NeedLogin
	}
	d.Title = strs.LoginTitle
	render(w, http.StatusOK, "login", d)
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		render(w, http.StatusNotFound, "error", &pageData{Title: "404", Error: "Not Found"})
		return
	}
	if r.Method != http.MethodGet {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	loginPage(w, r, baseData(r))
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		loginPage(w, r, baseData(r))
	case http.MethodPost:
		d := baseData(r)
		d.CSRF = ensureCookies(w, r)
		r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
		if err := r.ParseForm(); err != nil {
			d.Error = strs.ErrCSRF
			loginPageData(w, d)
			return
		}
		if !checkCSRF(r) {
			d.Error = strs.ErrCSRF
			loginPageData(w, d)
			return
		}
		if !postLimiter.allow(clientIP(r)) {
			d.Error = strs.ErrTooMany
			loginPageData(w, d)
			return
		}
		fakeDelay()
		// No account ever authenticates. Generic error, username kept.
		d.Username = r.FormValue("username")
		d.Error = strs.LoginFailed
		d.Title = strs.LoginTitle
		render(w, http.StatusOK, "login", d)
	default:
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}

func loginPageData(w http.ResponseWriter, d *pageData) {
	d.Title = strs.LoginTitle
	render(w, http.StatusOK, "login", d)
}

var (
	usernameRe = regexp.MustCompile(`^[A-Za-z0-9_]{3,20}$`)
	emailRe    = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
)

func handleRegister(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		d := baseData(r)
		d.CSRF = ensureCookies(w, r)
		d.Title = strs.RegisterTitle
		render(w, http.StatusOK, "register", d)
	case http.MethodPost:
		d := baseData(r)
		d.CSRF = ensureCookies(w, r)
		r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
		if err := r.ParseForm(); err != nil || !checkCSRF(r) {
			d.Error = strs.ErrCSRF
			d.Title = strs.RegisterTitle
			render(w, http.StatusOK, "register", d)
			return
		}
		if !postLimiter.allow(clientIP(r)) {
			d.Error = strs.ErrTooMany
			d.Title = strs.RegisterTitle
			render(w, http.StatusOK, "register", d)
			return
		}
		fakeDelay()
		d.Username = strings.TrimSpace(r.FormValue("username"))
		d.Email = strings.TrimSpace(r.FormValue("email"))
		d.Invite = strings.TrimSpace(r.FormValue("invite"))
		d.Agree = r.FormValue("agree") == "1"
		pw := r.FormValue("password")
		pw2 := r.FormValue("password2")

		if d.Username == "" {
			d.ErrUsername = strs.ErrUsernameReq
		} else if !usernameRe.MatchString(d.Username) {
			d.ErrUsername = strs.ErrUsernameFmt
		}
		if d.Email == "" {
			d.ErrEmail = strs.ErrEmailReq
		} else if !emailRe.MatchString(d.Email) {
			d.ErrEmail = strs.ErrEmailFmt
		}
		if pw == "" {
			d.ErrPassword = strs.ErrPasswordReq
		} else if len(pw) < 8 {
			d.ErrPassword = strs.ErrPasswordFmt
		}
		if pw != "" && pw2 != pw {
			d.ErrPassword2 = strs.ErrPasswordDiff
		}
		// The invite code is the designed wall: it never passes.
		if d.Invite == "" {
			d.ErrInvite = strs.ErrInviteReq
		} else {
			d.ErrInvite = strs.ErrInviteBad
		}
		if !d.Agree {
			d.ErrAgree = strs.ErrAgree
		}
		d.Title = strs.RegisterTitle
		render(w, http.StatusOK, "register", d)
	default:
		http.Redirect(w, r, "/register", http.StatusSeeOther)
	}
}

func handleForgot(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		d := baseData(r)
		d.CSRF = ensureCookies(w, r)
		d.Title = strs.ForgotTitle
		render(w, http.StatusOK, "forgot", d)
	case http.MethodPost:
		d := baseData(r)
		d.CSRF = ensureCookies(w, r)
		r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
		if err := r.ParseForm(); err != nil || !checkCSRF(r) {
			d.Error = strs.ErrCSRF
			d.Title = strs.ForgotTitle
			render(w, http.StatusOK, "forgot", d)
			return
		}
		if !postLimiter.allow(clientIP(r)) {
			d.Error = strs.ErrTooMany
			d.Title = strs.ForgotTitle
			render(w, http.StatusOK, "forgot", d)
			return
		}
		fakeDelay()
		d.Email = strings.TrimSpace(r.FormValue("email"))
		if d.Email == "" {
			d.ErrEmail = strs.ErrEmailReq
		} else if !emailRe.MatchString(d.Email) {
			d.ErrEmail = strs.ErrEmailFmt
		} else {
			d.Sent = true // always "sent", whether or not the account exists
		}
		d.Title = strs.ForgotTitle
		render(w, http.StatusOK, "forgot", d)
	default:
		http.Redirect(w, r, "/forgot", http.StatusSeeOther)
	}
}

func handleTerms(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Redirect(w, r, "/terms", http.StatusSeeOther)
		return
	}
	d := baseData(r)
	d.CSRF = ensureCookies(w, r)
	d.Title = strs.TermsTitle
	d.TermsBody = template.HTML(strings.ReplaceAll(strs.TermsBody, "@@NAME@@", cfg.name))
	d.PrivacyBody = template.HTML(strs.PrivacyBody)
	render(w, http.StatusOK, "terms", d)
}

func handleProtected(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/login?next="+r.URL.Path, http.StatusSeeOther)
}

func handleIcon(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if cfg.icondir == "" {
			http.NotFound(w, r)
			return
		}
		p := filepath.Join(cfg.icondir, name)
		if _, err := os.Stat(p); err != nil {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, p)
	}
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func withLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: 200}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(sw, r)
		// Method, path, status and duration only — never form values.
		log.Printf("%s %s %d %dms", r.Method, r.URL.Path, sw.status,
			time.Since(start).Milliseconds())
	})
}

func main() {
	flag.StringVar(&cfg.addr, "addr", "127.0.0.1:8081", "listen address")
	flag.StringVar(&cfg.name, "name", "Members Forum", "forum display name")
	flag.StringVar(&cfg.lang, "lang", "ja", "language: ja, en, zh or zh-TW")
	flag.StringVar(&cfg.accent, "accent", "#b08d57", "accent colour (CSS hex)")
	flag.StringVar(&cfg.icondir, "icondir", "", "directory with favicon.ico / apple-touch-icon.png / icon-512.png")
	flag.Parse()

	s, ok := locales[cfg.lang]
	if !ok {
		log.Fatalf("unknown lang %q", cfg.lang)
	}
	strs = s
	if err := loadTemplates(); err != nil {
		log.Fatalf("templates: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", handleRoot)
	mux.HandleFunc("/login", handleLogin)
	mux.HandleFunc("/register", handleRegister)
	mux.HandleFunc("/forgot", handleForgot)
	mux.HandleFunc("/terms", handleTerms)
	for _, p := range []string{
		"/forum", "/board", "/threads", "/thread", "/member", "/members",
		"/home", "/index", "/admin", "/mypage", "/profile", "/settings",
		"/messages", "/search", "/faq", "/rules",
	} {
		mux.HandleFunc(p, handleProtected)
	}
	mux.Handle("/static/", http.FileServerFS(assets))
	mux.HandleFunc("/favicon.ico", handleIcon("favicon.ico"))
	mux.HandleFunc("/apple-touch-icon.png", handleIcon("apple-touch-icon.png"))
	mux.HandleFunc("/icon-512.png", handleIcon("icon-512.png"))

	srv := &http.Server{
		Addr:              cfg.addr,
		Handler:           withLog(mux),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	log.Printf("fakeforum %q (%s) listening on %s", cfg.name, cfg.lang, cfg.addr)
	log.Fatal(srv.ListenAndServe())
}
