//go:build live

package jobimport

import (
	"net/http"
	"net/url"
	"os"
	"testing"
)

// Live smoke test against a real public posting (network required):
//
//	JOBIMPORT_URL=https://job-boards.greenhouse.io/<board>/jobs/<id> go test -tags live -run TestLive -v ./internal/jobimport
//
// Set JOBIMPORT_DIRECT=1 to use the real SSRF-guarded client; by default it uses the environment's HTTP proxy
// (the guard would only see the proxy's address there).
func TestLive(t *testing.T) {
	u, err := url.Parse(os.Getenv("JOBIMPORT_URL"))
	if err != nil || u.Host == "" {
		t.Skip("set JOBIMPORT_URL")
	}
	im := &Importer{Client: &http.Client{Transport: &http.Transport{Proxy: http.ProxyFromEnvironment}}}
	if os.Getenv("JOBIMPORT_DIRECT") != "" {
		im.Client = nil
	}
	j, err := im.extract(t.Context(), u)
	if err != nil {
		t.Fatal(err)
	}
	desc := j.Description
	if len(desc) > 600 {
		desc = desc[:600] + "…"
	}
	t.Logf("title=%q company=%q location=%q source=%s salary=%v-%v %s deadline=%v\n%s",
		j.Title, j.Company, j.Location, j.Source, deref(j.SalaryMin), deref(j.SalaryMax), j.SalaryCurrency, j.Deadline, desc)
	if j.Title == "" || len(j.Description) < 100 {
		t.Fatal("nothing extracted")
	}
}

func deref(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}
