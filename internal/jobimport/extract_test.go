package jobimport

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/offerbase/offerbase/internal/apperr"
)

func TestHTMLToText(t *testing.T) {
	got := htmlToText(`<p>We&rsquo;re hiring &amp; growing.</p><h3>You will</h3><ul><li>Build   APIs</li><li><p>Ship <b>fast</b></p></li></ul><p>Thanks<br>Team&nbsp;A</p>`)
	want := "We’re hiring & growing.\n\nYou will\n\n• Build APIs\n• Ship fast\n\nThanks\nTeam A"
	if got != want {
		t.Fatalf("got %q\nwant %q", got, want)
	}
	if got := htmlToText("Line one\n\n\n\nLine &amp; two"); got != "Line one\n\nLine & two" {
		t.Fatalf("plain text: %q", got)
	}
}

func TestJSONLD(t *testing.T) {
	page := `<html><head><title>Ignored</title>
<script type="application/ld+json">{"@context":"https://schema.org","@graph":[{"@type":"WebPage","name":"x"},
 {"@type":["JobPosting"],"title":"Data Engineer","description":"&lt;p&gt;Build pipelines&lt;/p&gt;&lt;ul&gt;&lt;li&gt;SQL&lt;/li&gt;&lt;/ul&gt;",
  "hiringOrganization":{"@type":"Organization","name":"Acme"},
  "jobLocation":[{"@type":"Place","address":{"addressLocality":"Berlin","addressCountry":{"name":"DE"}}},{"address":"Remote"}],
  "baseSalary":{"@type":"MonetaryAmount","currency":"EUR","value":{"@type":"QuantitativeValue","minValue":"70000","maxValue":90000,"unitText":"YEAR"}},
  "validThrough":"2027-01-31T23:59:00+01:00","employmentType":"FULL_TIME"}]}</script></head><body><p>body</p></body></html>`
	u, _ := url.Parse("https://careers.example.com/x")
	j, ok := fromHTML([]byte(page), u)
	if !ok || j.Title != "Data Engineer" || j.Company != "Acme" || j.Location != "Berlin, DE; Remote" ||
		j.Description != "Build pipelines\n\n• SQL" || j.SalaryCurrency != "EUR" || *j.SalaryMin != 70000 ||
		*j.SalaryMax != 90000 || *j.Deadline != "2027-01-31" {
		t.Fatalf("%+v", j)
	}

	hourly := `<script type="application/ld+json">[{"@type":"JobPosting","title":"Barista","description":"Coffee",
	  "baseSalary":{"currency":"USD","value":{"value":18,"unitText":"HOUR"}}}]</script>`
	if j, ok := fromHTML([]byte(hourly), u); !ok || j.Title != "Barista" || j.SalaryMin != nil || j.SalaryCurrency != "" {
		t.Fatalf("hourly: %+v", j)
	}
}

func TestFallbackText(t *testing.T) {
	page := `<html><head><title>Senior Go Engineer - Acme Careers</title><meta property="og:site_name" content="Acme">
<style>.x{}</style></head><body><nav>Home Jobs</nav><header>Logo</header>
<main><h1>Senior Go Engineer</h1><p>Join   our team.</p><script>track()</script><ul><li>Go</li><li>Postgres</li></ul></main>
<footer>© Acme</footer></body></html>`
	u, _ := url.Parse("https://www.acme.example/jobs/1")
	j, _ := fromHTML([]byte(page), u)
	if j.Title != "Senior Go Engineer - Acme Careers" || j.Company != "Acme" ||
		j.Description != "Senior Go Engineer\n\nJoin our team.\n\n• Go\n• Postgres" {
		t.Fatalf("%+v", j)
	}
	if j, _ := fromHTML([]byte(`<title>X</title><body>hi</body>`), u); j.Company != "acme.example" {
		t.Fatalf("host as company: %+v", j)
	}
}

// A page without JobPosting data only counts when it reads like one posting: anything else would be saved as a junk job.
func TestHTMLPosting(t *testing.T) {
	const prose = `<p>We are looking for an engineer. About the role: you will build our services. Requirements: Go and Postgres.</p>`
	for _, c := range []struct {
		name, url, body string
		want            bool
	}{
		{"career page without JSON-LD", "https://acme.example/careers/go-engineer", prose, true},
		{"home page", "https://acme.example/", prose, false},
		{"example.com", "https://example.com/x", `<p>This domain is for use in illustrative examples in documents. You may use this domain without permission.</p>`, false},
		{"job list", "https://acme.example/careers", `<p>2,338 jobs matched</p><ul><li>Go Engineer</li><li>Designer</li></ul><p>Qualifications and responsibilities.</p>`, false},
		{"repo page", "https://github.com/a/b", `<p>Open-source job search workspace: tracker, career evidence and resumes. Requirements: Docker.</p>`, false},
	} {
		u, _ := url.Parse(c.url)
		if _, ok := fromHTML([]byte("<title>T</title><body>"+c.body+"</body>"), u); ok != c.want {
			t.Errorf("%s: posting=%v, want %v", c.name, ok, c.want)
		}
	}
}

func TestSlugName(t *testing.T) {
	for in, want := range map[string]string{"linear": "Linear", "acme-labs": "Acme Labs", "OpenAI": "OpenAI"} {
		if got := slugName(in); got != want {
			t.Errorf("%s: %q", in, got)
		}
	}
}

func TestPublicOnly(t *testing.T) {
	for _, a := range []string{"127.0.0.1:80", "10.1.2.3:443", "172.16.0.1:80", "192.168.1.1:80", "169.254.169.254:80",
		"100.64.0.1:80", "0.0.0.0:80", "224.0.0.1:80", "[::1]:443", "[fc00::1]:443", "[fe80::1]:443", "[::]:80",
		"[::ffff:127.0.0.1]:80", "[64:ff9b::a00:1]:80", "8.8.8.8:22", "8.8.8.8:8080"} {
		if PublicOnly(a) == nil {
			t.Errorf("%s allowed", a)
		}
	}
	for _, a := range []string{"8.8.8.8:443", "93.184.215.14:80", "[2606:4700::1111]:443"} {
		if err := PublicOnly(a); err != nil {
			t.Errorf("%s blocked", a)
		}
	}
}

func TestDenied(t *testing.T) {
	for h, want := range map[string]bool{"www.linkedin.com": true, "linkedin.com": true, "uk.indeed.com": true,
		"indeed.co.uk": true, "www.glassdoor.de": true, "boards.greenhouse.io": false, "indeed": false, "notlinkedin.com": false} {
		if denied(h) != want {
			t.Errorf("%s: want %v", h, want)
		}
	}
}

func kindOf(err error) apperr.Kind {
	var e *apperr.Error
	if errors.As(err, &e) {
		return e.Kind
	}
	return 0
}

func TestFetchGuardAndLimits(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/big":
			w.Write(make([]byte, maxBodyBytes+10))
		case "/metadata":
			http.Redirect(w, r, "http://169.254.169.254/latest/meta-data/", http.StatusFound)
		case "/linkedin":
			http.Redirect(w, r, "https://www.linkedin.com/jobs/view/1", http.StatusFound)
		case "/loop":
			http.Redirect(w, r, "/loop", http.StatusFound)
		default:
			if r.UserAgent() != UserAgent {
				t.Errorf("user agent %q", r.UserAgent())
			}
			w.Write([]byte("ok"))
		}
	}))
	defer srv.Close()
	ctx := context.Background()
	srvAddr := srv.Listener.Addr().String()
	// Allow only the test server itself; everything else goes through the real guard.
	c := NewClient(func(a string) error {
		if a == srvAddr {
			return nil
		}
		return PublicOnly(a)
	})

	if b, _, err := get(ctx, c, srv.URL+"/"); err != nil || string(b) != "ok" {
		t.Fatalf("plain get: %q %v", b, err)
	}
	if _, _, err := get(ctx, NewClient(PublicOnly), srv.URL+"/"); err != errNotAllowed {
		t.Fatalf("loopback with default guard: %v", err)
	}
	if _, _, err := get(ctx, c, srv.URL+"/metadata"); err != errNotAllowed {
		t.Fatalf("redirect to link-local: %v", err)
	}
	if _, _, err := get(ctx, c, srv.URL+"/linkedin"); err != errDeniedSite {
		t.Fatalf("redirect to deny-listed site: %v", err)
	}
	if _, _, err := get(ctx, c, srv.URL+"/loop"); kindOf(err) != apperr.KindUpstream {
		t.Fatalf("redirect loop: %v", err)
	}
	if _, _, err := get(ctx, c, srv.URL+"/big"); kindOf(err) != apperr.KindUpstream || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("size limit: %v", err)
	}
}

func TestAshby(t *testing.T) {
	body := `{"apiVersion":"1","jobs":[{"id":"other","title":"No"},{"id":"7458d4e9","title":"Engineering Manager",
	  "location":"Remote - EU","descriptionHtml":"<p>Lead the team</p>","compensation":{"summaryComponents":[
	  {"compensationType":"Bonus","interval":"1 YEAR","currencyCode":"EUR","minValue":null,"maxValue":null},
	  {"compensationType":"Salary","interval":"1 YEAR","currencyCode":"EUR","minValue":150000,"maxValue":250000}]}}]}`
	j, ok := fromAshby([]byte(body), "Ashby", "7458D4E9")
	if !ok || j.Title != "Engineering Manager" || j.Company != "Ashby" || j.Location != "Remote - EU" ||
		j.Description != "Lead the team" || j.SalaryCurrency != "EUR" || *j.SalaryMin != 150000 || *j.SalaryMax != 250000 {
		t.Fatalf("%v %+v", ok, j)
	}
	if _, ok := fromAshby([]byte(body), "Ashby", "missing"); ok {
		t.Fatal("found a missing posting")
	}
}
