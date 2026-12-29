package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mipmip/hip/internal/config"
	"github.com/mipmip/hip/internal/fetch"
)

const (
	tgHandle   = "alice.example.com"
	tgOwnerDID = "did:plc:owneralice"
)

func tgFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/tangled/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

type tgServer struct {
	*httptest.Server
	mu       sync.Mutex
	requests []string
}

func (s *tgServer) record(r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests = append(s.requests, r.URL.Path)
}

func (s *tgServer) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.requests)
}

func newTGServer(t *testing.T, mux *http.ServeMux) *tgServer {
	t.Helper()
	s := &tgServer{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.record(r)
		mux.ServeHTTP(w, r)
	}))
	t.Cleanup(s.Close)
	return s
}

func resolveHandler(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/handle/"+tgHandle+"/.well-known/atproto-did" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, tgOwnerDID)
	}
}

func newTestTangled(srv *tgServer, cfg config.Provider) *Tangled {
	if cfg.Username == "" {
		cfg.Username = tgHandle
	}
	if cfg.Name == "" {
		cfg.Name = "tg"
	}
	cfg.Type = config.ProviderTangled
	cfg.APIURL = srv.URL
	tg := NewTangled(cfg, srv.Client())
	tg.plc = srv.URL + "/plc"
	tg.knotURL = func(string) string { return srv.URL + "/knot" }
	tg.handleURL = func(h string) string { return srv.URL + "/handle/" + h + "/.well-known/atproto-did" }
	tg.lookupTXT = func(string) ([]string, error) { return nil, errors.New("no such host") }
	tg.now = func() time.Time { return time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC) }
	return tg
}

func TestTangledURLs(t *testing.T) {
	cases := []struct {
		name       string
		knot       string
		port       int
		ssh, https string
	}{
		{"default knot", "knot1.tangled.sh", 2222, "git@tangled.org:alice.example.com/repo", "https://tangled.org/alice.example.com/repo"},
		{"empty knot", "", 2222, "git@tangled.org:alice.example.com/repo", "https://tangled.org/alice.example.com/repo"},
		{"self-hosted default port", "knot.example.org", 2222, "ssh://git@knot.example.org:2222/alice.example.com/repo", "https://knot.example.org/alice.example.com/repo"},
		{"self-hosted custom port", "knot.example.org", 22, "ssh://git@knot.example.org:22/alice.example.com/repo", "https://knot.example.org/alice.example.com/repo"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := tangledURLs(tc.knot, tc.port, tgHandle, "repo")
			if got.SSH != tc.ssh || got.HTTPS != tc.https {
				t.Fatalf("urls = %+v, want ssh %q https %q", got, tc.ssh, tc.https)
			}
			if got.Web != "https://tangled.org/alice.example.com/repo" {
				t.Fatalf("web = %q", got.Web)
			}
		})
	}
}

func TestTangledListRepos(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/handle/", resolveHandler(t))
	mux.HandleFunc("/xrpc/org.tangled.repo.listRepos", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("subject") != tgOwnerDID {
			t.Errorf("subject = %q", r.URL.Query().Get("subject"))
		}
		if r.URL.Query().Get("offset") != "0" {
			t.Errorf("offset = %q", r.URL.Query().Get("offset"))
		}
		w.Write(tgFixture(t, "list_repos.json"))
	})
	mux.HandleFunc("/xrpc/org.tangled.repo.getRepoByRepoDid", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("repoDid") {
		case "did:plc:repoone":
			w.Write(tgFixture(t, "repo_by_did.json"))
		case "did:plc:repotwo":
			w.Write([]byte(`{"knot":"knot-b.example.org","uri":"at://did:plc:repotwo/org.tangled.repo.manifest/self","value":{}}`))
		default:
			http.NotFound(w, r)
		}
	})
	srv := newTGServer(t, mux)

	tg := newTestTangled(srv, config.Provider{KnotSSHPorts: map[string]int{"knot-b.example.org": 2200}})
	repos, err := tg.ListRepos(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 2 {
		t.Fatalf("got %d repos, want 2", len(repos))
	}
	one, two := repos[0], repos[1]
	if one.Owner != tgHandle || one.Name != "testy" || one.Description != "a test repo" {
		t.Errorf("repo one = %+v", one)
	}
	if one.SSHURL != "git@tangled.org:alice.example.com/testy" || one.DefaultBranch != "main" || one.Fork {
		t.Errorf("repo one urls/branch/fork = %+v", one)
	}
	if one.Visibility != VisibilityPublic || one.Archived {
		t.Errorf("repo one visibility = %q archived = %v", one.Visibility, one.Archived)
	}
	if !one.UpdatedAt.Equal(time.Date(2026, 5, 10, 20, 43, 19, 0, time.UTC)) {
		t.Errorf("UpdatedAt = %v", one.UpdatedAt)
	}
	if two.Name != "forked" || !two.Fork || two.DefaultBranch != "main" {
		t.Errorf("repo two = %+v", two)
	}
	if two.SSHURL != "ssh://git@knot-b.example.org:2200/alice.example.com/forked" {
		t.Errorf("repo two ssh = %q", two.SSHURL)
	}

	noForks := false
	tg = newTestTangled(srv, config.Provider{IncludeForks: &noForks})
	repos, err = tg.ListRepos(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 1 || repos[0].Name != "testy" {
		t.Fatalf("include_forks=false: %+v", repos)
	}
}

func TestTangledFetchOwnerPaginates(t *testing.T) {
	const total = tangledPageLimit + 3
	mux := http.NewServeMux()
	mux.HandleFunc("/handle/", resolveHandler(t))
	mux.HandleFunc("/xrpc/org.tangled.repo.listRepos", func(w http.ResponseWriter, r *http.Request) {
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		n := tangledPageLimit
		if offset+n > total {
			n = total - offset
		}
		type item struct {
			URI   string         `json:"uri"`
			Value map[string]any `json:"value"`
		}
		items := make([]item, 0, n)
		for i := offset; i < offset+n; i++ {
			items = append(items, item{
				URI:   fmt.Sprintf("at://did:plc:r%d/org.tangled.repo.manifest/self", i),
				Value: map[string]any{"declaration": map[string]string{"name": fmt.Sprintf("r%d", i)}},
			})
		}
		json.NewEncoder(w).Encode(map[string]any{"items": items, "total": total})
	})
	mux.HandleFunc("/xrpc/org.tangled.repo.getRepoByRepoDid", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"knot":"knot1.tangled.sh","defaultBranch":"trunk","value":{}}`))
	})
	srv := newTGServer(t, mux)

	var mu sync.Mutex
	var pages []int
	emit := fetch.Emit(func(ev fetch.Event) {
		if ev.Kind == fetch.KindPageDone {
			mu.Lock()
			pages = append(pages, ev.Page)
			mu.Unlock()
		}
	})
	repos, err := newTestTangled(srv, config.Provider{}).FetchOwner(context.Background(), emit, tgHandle)
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != total {
		t.Fatalf("got %d repos, want %d", len(repos), total)
	}
	if repos[0].DefaultBranch != "trunk" {
		t.Errorf("default branch = %q", repos[0].DefaultBranch)
	}
	if len(pages) != 2 {
		t.Fatalf("page events = %v, want 2", pages)
	}
}

func TestTangledUnknownHandle(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/handle/", resolveHandler(t))
	srv := newTGServer(t, mux)
	_, err := newTestTangled(srv, config.Provider{}).ListRepos(context.Background(), []string{"nobody.example.com"})
	if err == nil || !strings.Contains(err.Error(), `"tg"`) || !strings.Contains(err.Error(), "nobody.example.com") {
		t.Fatalf("err = %v", err)
	}
}

func TestTangledListReposErrors(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/handle/", resolveHandler(t))
	mux.HandleFunc("/xrpc/org.tangled.repo.listRepos", func(w http.ResponseWriter, r *http.Request) {
		w.Write(tgFixture(t, "list_repos.json"))
	})
	mux.HandleFunc("/xrpc/org.tangled.repo.getRepoByRepoDid", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`not json`))
	})
	srv := newTGServer(t, mux)
	if _, err := newTestTangled(srv, config.Provider{}).ListRepos(context.Background(), nil); err == nil {
		t.Fatal("expected decode error")
	}
}

func TestTangledListOwners(t *testing.T) {
	owners, err := NewTangled(config.Provider{}, nil).ListOwners(context.Background())
	if err != nil || owners == nil || len(owners) != 0 {
		t.Fatalf("owners = %v, err = %v", owners, err)
	}
}

func detailsMux(t *testing.T) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/handle/", resolveHandler(t))
	mux.HandleFunc("/xrpc/org.tangled.repo.getRepoByName", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("owner") != tgOwnerDID {
			t.Errorf("owner = %q", r.URL.Query().Get("owner"))
		}
		if r.URL.Query().Get("name") != "testy" {
			http.Error(w, `{"error":"RepoNotFound"}`, http.StatusNotFound)
			return
		}
		w.Write(tgFixture(t, "repo_by_did.json"))
	})
	return mux
}

func TestTangledRepoDetails(t *testing.T) {
	mux := detailsMux(t)
	mux.HandleFunc("/xrpc/org.tangled.feed.countStars", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("subject") != "did:plc:repoone" {
			t.Errorf("subject = %q", r.URL.Query().Get("subject"))
		}
		w.Write(tgFixture(t, "count_stars.json"))
	})
	srv := newTGServer(t, mux)
	d, err := newTestTangled(srv, config.Provider{}).RepoDetails(context.Background(), tgHandle, "testy")
	if err != nil {
		t.Fatal(err)
	}
	if d.Stars != 3 || strings.Join(d.Topics, ",") != "go,cli" || d.Language != "" {
		t.Fatalf("details = %+v", d)
	}
	if _, err := newTestTangled(srv, config.Provider{}).RepoDetails(context.Background(), tgHandle, "missing"); err == nil {
		t.Fatal("expected error for missing repo")
	}
}

func TestTangledReadme(t *testing.T) {
	mux := detailsMux(t)
	readme := "# hello\n"
	mux.HandleFunc("/knot/xrpc/org.tangled.git.getBlob", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("repo") != "did:plc:repoone" || r.URL.Query().Get("path") != "README.md" {
			t.Errorf("query = %q", r.URL.RawQuery)
		}
		switch readme {
		case "":
			w.WriteHeader(http.StatusNotFound)
			w.Write(tgFixture(t, "blob_not_found.json"))
		case "boom":
			http.Error(w, "boom", http.StatusInternalServerError)
		default:
			w.Write([]byte(readme))
		}
	})
	srv := newTGServer(t, mux)
	tg := newTestTangled(srv, config.Provider{})

	got, err := tg.Readme(context.Background(), tgHandle, "testy")
	if err != nil || got != "# hello\n" {
		t.Fatalf("readme = %q, err = %v", got, err)
	}
	readme = ""
	got, err = tg.Readme(context.Background(), tgHandle, "testy")
	if err != nil || got != "" {
		t.Fatalf("missing readme = %q, err = %v", got, err)
	}
	readme = "boom"
	if _, err := tg.Readme(context.Background(), tgHandle, "testy"); err == nil {
		t.Fatal("expected error on 500")
	}
}

type createRecorder struct {
	order       []string
	sessionBody map[string]string
	svcQuery    map[string]string
	svcAuth     string
	createBody  map[string]string
	createAuth  string
	recordBody  map[string]any
	recordAuth  string
	sessionCode int
	putCode     int
}

func createMux(t *testing.T, rec *createRecorder, pdsURL func() string) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/handle/", resolveHandler(t))
	mux.HandleFunc("/plc/"+tgOwnerDID, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"id":%q,"service":[{"id":"#atproto_pds","type":"AtprotoPersonalDataServer","serviceEndpoint":%q}]}`, tgOwnerDID, pdsURL()+"/pds/")
	})
	mux.HandleFunc("/pds/xrpc/com.atproto.server.createSession", func(w http.ResponseWriter, r *http.Request) {
		rec.order = append(rec.order, "createSession")
		json.NewDecoder(r.Body).Decode(&rec.sessionBody)
		if rec.sessionCode != 0 {
			http.Error(w, `{"error":"AuthenticationRequired","message":"Invalid identifier or password"}`, rec.sessionCode)
			return
		}
		w.Write([]byte(`{"accessJwt":"access-jwt","did":"` + tgOwnerDID + `"}`))
	})
	mux.HandleFunc("/pds/xrpc/com.atproto.server.getServiceAuth", func(w http.ResponseWriter, r *http.Request) {
		rec.order = append(rec.order, "getServiceAuth")
		rec.svcAuth = r.Header.Get("Authorization")
		rec.svcQuery = map[string]string{
			"aud": r.URL.Query().Get("aud"),
			"lxm": r.URL.Query().Get("lxm"),
			"exp": r.URL.Query().Get("exp"),
		}
		w.Write([]byte(`{"token":"service-token"}`))
	})
	mux.HandleFunc("/knot/xrpc/org.tangled.repo.createRepo", func(w http.ResponseWriter, r *http.Request) {
		rec.order = append(rec.order, "createRepo")
		rec.createAuth = r.Header.Get("Authorization")
		json.NewDecoder(r.Body).Decode(&rec.createBody)
		w.Write([]byte(`{"did":"did:plc:newrepo","key":"zkey"}`))
	})
	mux.HandleFunc("/pds/xrpc/com.atproto.repo.putRecord", func(w http.ResponseWriter, r *http.Request) {
		rec.order = append(rec.order, "putRecord")
		rec.recordAuth = r.Header.Get("Authorization")
		json.NewDecoder(r.Body).Decode(&rec.recordBody)
		if rec.putCode != 0 {
			http.Error(w, `{"error":"InternalServerError"}`, rec.putCode)
			return
		}
		w.Write([]byte(`{"uri":"at://x","cid":"y"}`))
	})
	return mux
}

func tgCreateCfg() config.Provider {
	return config.Provider{
		Knot:         "knot.example.org",
		KnotSSHPorts: map[string]int{"knot.example.org": 22},
		Auth:         config.Auth{Env: "HIP_TANGLED_TOKEN"},
	}
}

func TestTangledCreateRepo(t *testing.T) {
	t.Setenv("HIP_TANGLED_TOKEN", "app-pass")
	rec := &createRecorder{}
	var srv *tgServer
	srv = newTGServer(t, createMux(t, rec, func() string { return srv.URL }))

	repo, err := newTestTangled(srv, tgCreateCfg()).CreateRepo(context.Background(), CreateRepoOptions{
		Owner: tgHandle, Name: "NewRepo", Description: "desc", Visibility: VisibilityPublic,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(rec.order, ","); got != "createSession,getServiceAuth,createRepo,putRecord" {
		t.Fatalf("order = %s", got)
	}
	if rec.sessionBody["identifier"] != tgOwnerDID || rec.sessionBody["password"] != "app-pass" {
		t.Errorf("session body = %v", rec.sessionBody)
	}
	if rec.svcAuth != "Bearer access-jwt" || rec.svcQuery["aud"] != "did:web:knot.example.org" || rec.svcQuery["lxm"] != "org.tangled.repo.createRepo" {
		t.Errorf("service auth = %q %v", rec.svcAuth, rec.svcQuery)
	}
	if rec.svcQuery["exp"] != strconv.FormatInt(time.Date(2026, 12, 9, 12, 1, 0, 0, time.UTC).Unix(), 10) {
		t.Errorf("exp = %q", rec.svcQuery["exp"])
	}
	if rec.createAuth != "Bearer service-token" {
		t.Errorf("create auth = %q", rec.createAuth)
	}
	if rec.createBody["name"] != "NewRepo" || rec.createBody["description"] != "desc" || rec.createBody["defaultBranch"] != "main" || rec.createBody["createdAt"] != "2026-12-09T12:00:00Z" {
		t.Errorf("create body = %v", rec.createBody)
	}
	if rec.recordAuth != "Bearer access-jwt" {
		t.Errorf("record auth = %q", rec.recordAuth)
	}
	if rec.recordBody["repo"] != tgOwnerDID || rec.recordBody["collection"] != "org.tangled.repo.declaration" || rec.recordBody["rkey"] != "newrepo" {
		t.Errorf("record body = %v", rec.recordBody)
	}
	record, _ := rec.recordBody["record"].(map[string]any)
	if record["repo"] != "did:plc:newrepo" || record["$type"] != "org.tangled.repo.declaration" || record["createdAt"] != "2026-12-09T12:00:00Z" {
		t.Errorf("record = %v", record)
	}
	if repo.Owner != tgHandle || repo.Name != "NewRepo" || repo.Visibility != VisibilityPublic || repo.DefaultBranch != "main" {
		t.Errorf("repo = %+v", repo)
	}
	if repo.SSHURL != "ssh://git@knot.example.org:22/alice.example.com/NewRepo" || repo.WebURL != "https://tangled.org/alice.example.com/NewRepo" {
		t.Errorf("repo urls = %+v", repo)
	}
}

func TestTangledCreatePreflight(t *testing.T) {
	cases := []struct {
		name    string
		env     string
		opts    CreateRepoOptions
		wantErr string
	}{
		{"private", "pw", CreateRepoOptions{Owner: tgHandle, Name: "r", Visibility: VisibilityPrivate}, "private Tangled repositories are not supported"},
		{"default visibility is private", "pw", CreateRepoOptions{Owner: tgHandle, Name: "r"}, "private Tangled repositories are not supported"},
		{"other owner", "pw", CreateRepoOptions{Owner: "bob.example.com", Name: "r", Visibility: VisibilityPublic}, `not "bob.example.com"`},
		{"missing credential", "", CreateRepoOptions{Owner: tgHandle, Name: "r", Visibility: VisibilityPublic}, "HIP_TANGLED_TOKEN"},
		{"missing name", "pw", CreateRepoOptions{Owner: tgHandle, Visibility: VisibilityPublic}, "name is required"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HIP_TANGLED_TOKEN", tc.env)
			srv := newTGServer(t, http.NewServeMux())
			_, err := newTestTangled(srv, tgCreateCfg()).CreateRepo(context.Background(), tc.opts)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("err = %v, want containing %q", err, tc.wantErr)
			}
			if n := srv.count(); n != 0 {
				t.Fatalf("%d requests made, want 0", n)
			}
		})
	}
}

func TestTangledCreateAuthFailure(t *testing.T) {
	t.Setenv("HIP_TANGLED_TOKEN", "wrong")
	rec := &createRecorder{sessionCode: http.StatusUnauthorized}
	var srv *tgServer
	srv = newTGServer(t, createMux(t, rec, func() string { return srv.URL }))
	_, err := newTestTangled(srv, tgCreateCfg()).CreateRepo(context.Background(), CreateRepoOptions{
		Owner: tgHandle, Name: "r", Visibility: VisibilityPublic,
	})
	if err == nil || !strings.Contains(err.Error(), "app password") {
		t.Fatalf("err = %v, want permission hint", err)
	}
	if strings.Join(rec.order, ",") != "createSession" {
		t.Fatalf("order = %v", rec.order)
	}
}

func TestTangledCreateDeclarationFailure(t *testing.T) {
	t.Setenv("HIP_TANGLED_TOKEN", "app-pass")
	rec := &createRecorder{putCode: http.StatusInternalServerError}
	var srv *tgServer
	srv = newTGServer(t, createMux(t, rec, func() string { return srv.URL }))
	_, err := newTestTangled(srv, tgCreateCfg()).CreateRepo(context.Background(), CreateRepoOptions{
		Owner: tgHandle, Name: "r", Visibility: VisibilityPublic,
	})
	if err == nil || !strings.Contains(err.Error(), "may exist on knot knot.example.org") {
		t.Fatalf("err = %v", err)
	}
}

func TestTangledPDSFor(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/plc/did:plc:nopds", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"service":[]}`))
	})
	srv := newTGServer(t, mux)
	tg := newTestTangled(srv, config.Provider{})
	if _, err := tg.pdsFor(context.Background(), "did:plc:nopds"); err == nil || !strings.Contains(err.Error(), "no PDS") {
		t.Fatalf("err = %v", err)
	}
	if _, err := tg.pdsFor(context.Background(), "did:key:abc"); err == nil || !strings.Contains(err.Error(), "unsupported DID") {
		t.Fatalf("err = %v", err)
	}
}

func TestTangledCreatePermissionHint(t *testing.T) {
	if h := createPermissionHint(config.ProviderTangled, VisibilityPublic); !strings.Contains(h, "app password") {
		t.Fatalf("hint = %q", h)
	}
}

func TestRepoDIDFromURI(t *testing.T) {
	if got := repoDIDFromURI("at://did:plc:abc/org.tangled.repo.manifest/self"); got != "did:plc:abc" {
		t.Fatalf("got %q", got)
	}
	if got := repoDIDFromURI("at://did:plc:abc"); got != "did:plc:abc" {
		t.Fatalf("got %q", got)
	}
}

func TestTangledResolveDNSFallback(t *testing.T) {
	srv := newTGServer(t, http.NewServeMux())
	tg := newTestTangled(srv, config.Provider{})
	tg.lookupTXT = func(name string) ([]string, error) {
		if name != "_atproto.dns.example.com" {
			return nil, errors.New("no such host")
		}
		return []string{"other=1", "did=did:plc:fromdns"}, nil
	}
	did, err := tg.resolveDID(context.Background(), "dns.example.com")
	if err != nil || did != "did:plc:fromdns" {
		t.Fatalf("did = %q, err = %v", did, err)
	}
	tg.lookupTXT = func(string) ([]string, error) { return []string{"nothing"}, nil }
	if _, err := tg.resolveDID(context.Background(), "dns.example.com"); err == nil || !strings.Contains(err.Error(), "no did= record") {
		t.Fatalf("err = %v", err)
	}
}

type fakeTangledCLI struct {
	path string
	args []string
	env  []string
	out  []byte
	err  error
}

func (f *fakeTangledCLI) install(tg *Tangled, found bool) {
	tg.lookPath = func(file string) (string, error) {
		if !found {
			return "", errors.New("not found")
		}
		return "/bin/" + file, nil
	}
	tg.runCLI = func(_ context.Context, path string, args, env []string) ([]byte, error) {
		f.path, f.args, f.env = path, args, env
		return f.out, f.err
	}
}

func TestTangledCreateViaCLI(t *testing.T) {
	t.Setenv("HIP_TANGLED_TOKEN", "")
	srv := newTGServer(t, http.NewServeMux())
	cfg := tgCreateCfg()
	cfg.Auth.CLI = "tangled"
	cfg.Knot = "knot-a.example.org"
	cfg.KnotSSHPorts = map[string]int{"knot-a.example.org": 22}
	tg := newTestTangled(srv, cfg)
	f := &fakeTangledCLI{}
	f.install(tg, true)

	repo, err := tg.CreateRepo(context.Background(), CreateRepoOptions{Owner: tgHandle, Name: "new", Description: "d", Visibility: VisibilityPublic})
	if err != nil {
		t.Fatal(err)
	}
	if n := srv.count(); n != 0 {
		t.Fatalf("%d HTTP requests made, want 0", n)
	}
	if f.path != "/bin/tangled" {
		t.Errorf("path = %q", f.path)
	}
	want := []string{"repo", "create", "new", "--user", tgHandle, "--knot", "knot-a.example.org",
		"--visibility", "public", "--default-branch", "main", "--template", "json", "--quiet", "--description", "d"}
	if strings.Join(f.args, " ") != strings.Join(want, " ") {
		t.Errorf("args = %q\nwant  %q", f.args, want)
	}
	if !strings.Contains(strings.Join(f.env, " "), "TANGLED_INTERACTIVE=never") {
		t.Errorf("env = %q, want headless settings", f.env)
	}
	if repo.SSHURL != "ssh://git@knot-a.example.org:22/alice.example.com/new" || repo.DefaultBranch != "main" || repo.Visibility != VisibilityPublic {
		t.Errorf("repo = %+v", repo)
	}
}

func TestTangledCreateViaCLINoDescription(t *testing.T) {
	srv := newTGServer(t, http.NewServeMux())
	cfg := tgCreateCfg()
	cfg.Auth.CLI = "tangled"
	tg := newTestTangled(srv, cfg)
	f := &fakeTangledCLI{}
	f.install(tg, true)
	if _, err := tg.CreateRepo(context.Background(), CreateRepoOptions{Owner: tgHandle, Name: "new", Visibility: VisibilityPublic}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(f.args, " "), "--description") {
		t.Errorf("args = %q, want no description", f.args)
	}
}

func TestTangledCreateViaCLIFailure(t *testing.T) {
	cases := []struct {
		name string
		out  []byte
		want string
	}{
		{"stderr", []byte("error: not logged in\n"), "not logged in"},
		{"no output", nil, "exit status 1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := newTGServer(t, http.NewServeMux())
			cfg := tgCreateCfg()
			cfg.Auth.CLI = "tangled"
			tg := newTestTangled(srv, cfg)
			f := &fakeTangledCLI{out: tc.out, err: errors.New("exit status 1")}
			f.install(tg, true)
			_, err := tg.CreateRepo(context.Background(), CreateRepoOptions{Owner: tgHandle, Name: "new", Visibility: VisibilityPublic})
			if err == nil || !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), "tangled auth login "+tgHandle) {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

func TestTangledCreateCLIMissingFallsBack(t *testing.T) {
	t.Setenv("HIP_TANGLED_TOKEN", "")
	srv := newTGServer(t, http.NewServeMux())
	cfg := tgCreateCfg()
	cfg.Auth.CLI = "tangled"
	tg := newTestTangled(srv, cfg)
	f := &fakeTangledCLI{}
	f.install(tg, false)
	_, err := tg.CreateRepo(context.Background(), CreateRepoOptions{Owner: tgHandle, Name: "new", Visibility: VisibilityPublic})
	if err == nil || !strings.Contains(err.Error(), "HIP_TANGLED_TOKEN") {
		t.Fatalf("err = %v, want app password fallback error", err)
	}
	if f.args != nil {
		t.Errorf("CLI ran with %q", f.args)
	}
}

func TestTangledCreateCLIPreflight(t *testing.T) {
	srv := newTGServer(t, http.NewServeMux())
	cfg := tgCreateCfg()
	cfg.Auth.CLI = "tangled"
	tg := newTestTangled(srv, cfg)
	f := &fakeTangledCLI{}
	f.install(tg, true)
	_, err := tg.CreateRepo(context.Background(), CreateRepoOptions{Owner: tgHandle, Name: "new", Visibility: VisibilityPrivate})
	if err == nil || f.args != nil {
		t.Fatalf("err = %v, args = %q; want rejection before running the CLI", err, f.args)
	}
}

func TestExecTangledCLI(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	if _, err := execTangledCLI(context.Background(), sh, []string{"-c", "test \"$TANGLED_PAGER\" = cat"}, tangledHeadlessEnv); err != nil {
		t.Fatalf("headless env not passed: %v", err)
	}
	out, err := execTangledCLI(context.Background(), sh, []string{"-c", "echo boom >&2; exit 3"}, nil)
	if err == nil || strings.TrimSpace(string(out)) != "boom" {
		t.Fatalf("out = %q, err = %v", out, err)
	}
}
