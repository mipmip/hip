package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/mipmip/hip/internal/config"
	"github.com/mipmip/hip/internal/fetch"
)

const (
	defaultTangledIndex  = "https://api.tangled.org"
	defaultPLCDirectory  = "https://plc.directory"
	tangledWebHost       = "tangled.org"
	tangledPageLimit     = 100
	tangledDefaultBranch = "main"

	tangledCollectionDeclaration = "org.tangled.repo.declaration"
	tangledLXMCreateRepo         = "org.tangled.repo.createRepo"
	tangledSourceTangled         = "org.tangled.repo.defs#sourceTangled"
)

type Tangled struct {
	cfg       config.Provider
	client    *http.Client
	index     string
	plc       string
	knotURL   func(host string) string
	handleURL func(handle string) string
	lookupTXT func(name string) ([]string, error)
	env       EnvLookup
	now       func() time.Time
	lookPath  func(file string) (string, error)
	runCLI    func(ctx context.Context, path string, args, env []string) ([]byte, error)
}

func NewTangled(cfg config.Provider, httpClient *http.Client) *Tangled {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	index := strings.TrimRight(cfg.APIURL, "/")
	if index == "" {
		index = defaultTangledIndex
	}
	if cfg.Knot == "" {
		cfg.Knot = config.DefaultTangledKnot
	}
	return &Tangled{
		cfg:       cfg,
		client:    httpClient,
		index:     index,
		plc:       defaultPLCDirectory,
		knotURL:   func(host string) string { return "https://" + host },
		handleURL: func(handle string) string { return "https://" + handle + "/.well-known/atproto-did" },
		lookupTXT: net.LookupTXT,
		env:       osLookupEnv,
		now:       time.Now,
		lookPath:  exec.LookPath,
		runCLI:    execTangledCLI,
	}
}

type tangledManifest struct {
	Declaration struct {
		Name  string `json:"name"`
		Owner string `json:"owner"`
	} `json:"declaration"`
	Description string          `json:"description"`
	Topics      []string        `json:"topics"`
	Source      json.RawMessage `json:"source"`
	CreatedAt   time.Time       `json:"createdAt"`
}

func (m tangledManifest) isFork() bool {
	if len(m.Source) == 0 {
		return false
	}
	var s struct {
		Type string `json:"$type"`
	}
	return json.Unmarshal(m.Source, &s) == nil && s.Type == tangledSourceTangled
}

type tangledRepoView struct {
	URI           string          `json:"uri"`
	Knot          string          `json:"knot"`
	DefaultBranch string          `json:"defaultBranch"`
	Value         tangledManifest `json:"value"`
}

func repoDIDFromURI(uri string) string {
	rest := strings.TrimPrefix(uri, "at://")
	if i := strings.Index(rest, "/"); i >= 0 {
		return rest[:i]
	}
	return rest
}

type tangledURLSet struct {
	SSH, HTTPS, Web string
}

func tangledURLs(knot string, port int, handle, name string) tangledURLSet {
	web := fmt.Sprintf("https://%s/%s/%s", tangledWebHost, handle, name)
	if knot == "" || knot == config.DefaultTangledKnot {
		return tangledURLSet{
			SSH:   fmt.Sprintf("git@%s:%s/%s", tangledWebHost, handle, name),
			HTTPS: web,
			Web:   web,
		}
	}
	return tangledURLSet{
		SSH:   fmt.Sprintf("ssh://git@%s:%d/%s/%s", knot, port, handle, name),
		HTTPS: fmt.Sprintf("https://%s/%s/%s", knot, handle, name),
		Web:   web,
	}
}

func (t *Tangled) toRepo(handle string, v tangledRepoView) Repo {
	name := v.Value.Declaration.Name
	urls := tangledURLs(v.Knot, t.cfg.TangledSSHPort(v.Knot), handle, name)
	return Repo{
		Owner:         handle,
		Name:          name,
		Description:   v.Value.Description,
		SSHURL:        urls.SSH,
		HTTPSURL:      urls.HTTPS,
		WebURL:        urls.Web,
		DefaultBranch: defaultBranchOrMain(v.DefaultBranch),
		Fork:          v.Value.isFork(),
		Visibility:    VisibilityPublic,
		UpdatedAt:     v.Value.CreatedAt,
	}
}

func (t *Tangled) getJSON(ctx context.Context, u string, out any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := t.client.Do(req)
	if err != nil {
		return 0, err
	}
	body, err := readAllAndClose(resp)
	if err != nil {
		return resp.StatusCode, err
	}
	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, fmt.Errorf("tangled: %s: %s: %s", stripQuery(u), resp.Status, strings.TrimSpace(string(body)))
	}
	if err := json.Unmarshal(body, out); err != nil {
		return resp.StatusCode, fmt.Errorf("tangled: decoding %s: %w", stripQuery(u), err)
	}
	return resp.StatusCode, nil
}

func stripQuery(u string) string {
	if i := strings.Index(u, "?"); i >= 0 {
		return u[:i]
	}
	return u
}

func (t *Tangled) resolveDID(ctx context.Context, handle string) (string, error) {
	did, httpErr := t.resolveDIDWellKnown(ctx, handle)
	if httpErr == nil {
		return did, nil
	}
	did, dnsErr := t.resolveDIDDNS(handle)
	if dnsErr == nil {
		return did, nil
	}
	return "", fmt.Errorf("provider %q: cannot resolve Tangled handle %q: %v; %v", t.cfg.Name, handle, httpErr, dnsErr)
}

func (t *Tangled) resolveDIDWellKnown(ctx context.Context, handle string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, t.handleURL(handle), nil)
	if err != nil {
		return "", err
	}
	resp, err := t.client.Do(req)
	if err != nil {
		return "", err
	}
	body, err := readAllAndClose(resp)
	if err != nil {
		return "", err
	}
	did := strings.TrimSpace(string(body))
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(did, "did:") {
		return "", fmt.Errorf("well-known lookup: %s", resp.Status)
	}
	return did, nil
}

func (t *Tangled) resolveDIDDNS(handle string) (string, error) {
	records, err := t.lookupTXT("_atproto." + handle)
	if err != nil {
		return "", fmt.Errorf("dns lookup: %w", err)
	}
	for _, r := range records {
		if did, ok := strings.CutPrefix(r, "did="); ok && strings.HasPrefix(did, "did:") {
			return did, nil
		}
	}
	return "", fmt.Errorf("dns lookup: no did= record")
}

func (t *Tangled) repoByDID(ctx context.Context, repoDID string) (tangledRepoView, error) {
	var v tangledRepoView
	u := t.index + "/xrpc/org.tangled.repo.getRepoByRepoDid?repoDid=" + url.QueryEscape(repoDID)
	_, err := t.getJSON(ctx, u, &v)
	return v, err
}

func (t *Tangled) repoByName(ctx context.Context, owner, name string) (tangledRepoView, error) {
	did, err := t.resolveDID(ctx, owner)
	if err != nil {
		return tangledRepoView{}, err
	}
	var v tangledRepoView
	u := fmt.Sprintf("%s/xrpc/org.tangled.repo.getRepoByName?owner=%s&name=%s", t.index, url.QueryEscape(did), url.QueryEscape(name))
	_, err = t.getJSON(ctx, u, &v)
	return v, err
}

func (t *Tangled) ListRepos(ctx context.Context, owners []string) ([]Repo, error) {
	return listReposOverFetch(ctx, owners, &t.cfg, t.FetchOwner)
}

func (t *Tangled) FetchOwner(ctx context.Context, emit fetch.Emit, owner string) ([]Repo, error) {
	did, err := t.resolveDID(ctx, owner)
	if err != nil {
		emit.Started(t.cfg.Name, owner)
		emit.Failed(t.cfg.Name, owner, err)
		return nil, err
	}

	fetchPage := func(ctx context.Context, page int) (fetch.Page[Repo], error) {
		var list struct {
			Items []struct {
				URI   string          `json:"uri"`
				Value tangledManifest `json:"value"`
			} `json:"items"`
			Total int `json:"total"`
		}
		u := fmt.Sprintf("%s/xrpc/org.tangled.repo.listRepos?subject=%s&limit=%d&offset=%d",
			t.index, url.QueryEscape(did), tangledPageLimit, (page-1)*tangledPageLimit)
		if _, err := t.getJSON(ctx, u, &list); err != nil {
			return fetch.Page[Repo]{}, err
		}
		items := make([]Repo, 0, len(list.Items))
		for _, it := range list.Items {
			view, err := t.repoByDID(ctx, repoDIDFromURI(it.URI))
			if err != nil {
				return fetch.Page[Repo]{}, err
			}
			view.Value = it.Value
			items = append(items, t.toRepo(owner, view))
		}
		out := fetch.Page[Repo]{Items: items}
		if page == 1 {
			out.TotalPages = (list.Total + tangledPageLimit - 1) / tangledPageLimit
		}
		return out, nil
	}

	repos, err := fetch.Pages(ctx, emit, t.cfg.Name, owner, tangledPageLimit, fetchPage, repoKey)
	if err != nil {
		return nil, err
	}
	return FilterRepos(&t.cfg, repos), nil
}

func (t *Tangled) ListOwners(context.Context) ([]string, error) {
	return []string{}, nil
}

func (t *Tangled) RepoDetails(ctx context.Context, owner, name string) (Details, error) {
	view, err := t.repoByName(ctx, owner, name)
	if err != nil {
		return Details{}, err
	}
	var stars struct {
		Count int `json:"count"`
	}
	u := t.index + "/xrpc/org.tangled.feed.countStars?subject=" + url.QueryEscape(repoDIDFromURI(view.URI))
	if _, err := t.getJSON(ctx, u, &stars); err != nil {
		return Details{}, err
	}
	return Details{Stars: stars.Count, Topics: view.Value.Topics}, nil
}

func (t *Tangled) Readme(ctx context.Context, owner, name string) (string, error) {
	view, err := t.repoByName(ctx, owner, name)
	if err != nil {
		return "", err
	}
	knot := view.Knot
	if knot == "" {
		knot = config.DefaultTangledKnot
	}
	u := fmt.Sprintf("%s/xrpc/org.tangled.git.getBlob?repo=%s&path=README.md",
		t.knotURL(knot), url.QueryEscape(repoDIDFromURI(view.URI)))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return "", err
	}
	resp, err := t.client.Do(req)
	if err != nil {
		return "", err
	}
	body, err := readAllAndClose(resp)
	if err != nil {
		return "", err
	}
	switch resp.StatusCode {
	case http.StatusOK:
		return string(body), nil
	case http.StatusNotFound:
		return "", nil
	default:
		return "", fmt.Errorf("tangled: %s: %s: %s", stripQuery(u), resp.Status, strings.TrimSpace(string(body)))
	}
}

func (t *Tangled) pdsFor(ctx context.Context, did string) (string, error) {
	var doc struct {
		Service []struct {
			ID              string `json:"id"`
			ServiceEndpoint string `json:"serviceEndpoint"`
		} `json:"service"`
	}
	var u string
	switch {
	case strings.HasPrefix(did, "did:plc:"):
		u = t.plc + "/" + did
	case strings.HasPrefix(did, "did:web:"):
		u = "https://" + strings.TrimPrefix(did, "did:web:") + "/.well-known/did.json"
	default:
		return "", fmt.Errorf("tangled: unsupported DID method in %q", did)
	}
	if _, err := t.getJSON(ctx, u, &doc); err != nil {
		return "", err
	}
	for _, s := range doc.Service {
		if s.ID == "#atproto_pds" || strings.HasSuffix(s.ID, "#atproto_pds") {
			return strings.TrimRight(s.ServiceEndpoint, "/"), nil
		}
	}
	return "", fmt.Errorf("tangled: DID %q has no PDS endpoint", did)
}

func (t *Tangled) CreateRepo(ctx context.Context, opts CreateRepoOptions) (Repo, error) {
	opts, err := normalizeCreateOptions(opts)
	if err != nil {
		return Repo{}, err
	}
	if opts.Visibility == VisibilityPrivate {
		return Repo{}, fmt.Errorf("provider %q: private Tangled repositories are not supported; choose public", t.cfg.Name)
	}
	if !strings.EqualFold(opts.Owner, t.cfg.Username) {
		return Repo{}, fmt.Errorf("provider %q: can only create repositories for %q, not %q", t.cfg.Name, t.cfg.Username, opts.Owner)
	}
	if t.cfg.Auth.CLI != "" {
		if path, err := t.lookPath(t.cfg.Auth.CLI); err == nil {
			return t.createViaCLI(ctx, path, opts)
		}
	}
	password, err := ResolveToken(&t.cfg, nil, t.env)
	if err != nil {
		return Repo{}, err
	}

	ownerDID, err := t.resolveDID(ctx, t.cfg.Username)
	if err != nil {
		return Repo{}, err
	}
	pds, err := t.pdsFor(ctx, ownerDID)
	if err != nil {
		return Repo{}, err
	}
	hint := createPermissionHint(config.ProviderTangled, opts.Visibility)

	var session struct {
		AccessJwt string `json:"accessJwt"`
	}
	path := "/xrpc/com.atproto.server.createSession"
	body, status, err := postJSON(ctx, t.client, pds+path, map[string]string{
		"identifier": ownerDID,
		"password":   password,
	}, nil)
	if err != nil {
		return Repo{}, err
	}
	if status != http.StatusOK {
		return Repo{}, createHTTPError("tangled", path, authStatus(status), body, hint)
	}
	if err := json.Unmarshal(body, &session); err != nil || session.AccessJwt == "" {
		return Repo{}, fmt.Errorf("tangled: %s: no access token in response", path)
	}
	bearer := map[string]string{"Authorization": "Bearer " + session.AccessJwt}

	knot := t.cfg.Knot
	var svc struct {
		Token string `json:"token"`
	}
	exp := t.now().Add(time.Minute).Unix()
	u := fmt.Sprintf("%s/xrpc/com.atproto.server.getServiceAuth?aud=%s&lxm=%s&exp=%d",
		pds, url.QueryEscape("did:web:"+knot), url.QueryEscape(tangledLXMCreateRepo), exp)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return Repo{}, err
	}
	req.Header.Set("Authorization", bearer["Authorization"])
	resp, err := t.client.Do(req)
	if err != nil {
		return Repo{}, err
	}
	body, err = readAllAndClose(resp)
	if err != nil {
		return Repo{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return Repo{}, createHTTPError("tangled", "/xrpc/com.atproto.server.getServiceAuth", authStatus(resp.StatusCode), body, hint)
	}
	if err := json.Unmarshal(body, &svc); err != nil || svc.Token == "" {
		return Repo{}, fmt.Errorf("tangled: getServiceAuth: no token in response")
	}

	createdAt := t.now().UTC().Format(time.RFC3339)
	createBody := map[string]string{
		"name":          opts.Name,
		"defaultBranch": tangledDefaultBranch,
		"createdAt":     createdAt,
	}
	if opts.Description != "" {
		createBody["description"] = opts.Description
	}
	path = "/xrpc/" + tangledLXMCreateRepo
	body, status, err = postJSON(ctx, t.client, t.knotURL(knot)+path, createBody,
		map[string]string{"Authorization": "Bearer " + svc.Token})
	if err != nil {
		return Repo{}, err
	}
	if status != http.StatusOK {
		return Repo{}, createHTTPError("tangled "+knot, path, authStatus(status), body, hint)
	}
	var created struct {
		DID string `json:"did"`
	}
	if err := json.Unmarshal(body, &created); err != nil || created.DID == "" {
		return Repo{}, fmt.Errorf("tangled: knot %s did not return a repository DID", knot)
	}

	path = "/xrpc/com.atproto.repo.putRecord"
	body, status, err = postJSON(ctx, t.client, pds+path, map[string]any{
		"repo":       ownerDID,
		"collection": tangledCollectionDeclaration,
		"rkey":       strings.ToLower(opts.Name),
		"record": map[string]string{
			"$type":     tangledCollectionDeclaration,
			"repo":      created.DID,
			"createdAt": createdAt,
		},
	}, bearer)
	if err == nil && status != http.StatusOK {
		err = fmt.Errorf("%s: %s", http.StatusText(status), strings.TrimSpace(string(body)))
	}
	if err != nil {
		return Repo{}, fmt.Errorf("tangled: repository %q may exist on knot %s (%s) but is not listed on Tangled: declaring it failed: %w",
			opts.Name, knot, created.DID, err)
	}

	return t.createdRepo(opts), nil
}

func (t *Tangled) createdRepo(opts CreateRepoOptions) Repo {
	knot := t.cfg.Knot
	urls := tangledURLs(knot, t.cfg.TangledSSHPort(knot), t.cfg.Username, opts.Name)
	return Repo{
		Owner:         t.cfg.Username,
		Name:          opts.Name,
		Description:   opts.Description,
		SSHURL:        urls.SSH,
		HTTPSURL:      urls.HTTPS,
		WebURL:        urls.Web,
		DefaultBranch: tangledDefaultBranch,
		Visibility:    VisibilityPublic,
		UpdatedAt:     t.now(),
	}
}

func (t *Tangled) createViaCLI(ctx context.Context, path string, opts CreateRepoOptions) (Repo, error) {
	args := []string{
		"repo", "create", opts.Name,
		"--user", t.cfg.Username,
		"--knot", t.cfg.Knot,
		"--visibility", VisibilityPublic,
		"--default-branch", tangledDefaultBranch,
		"--template", "json",
		"--quiet",
	}
	if opts.Description != "" {
		args = append(args, "--description", opts.Description)
	}
	out, err := t.runCLI(ctx, path, args, tangledHeadlessEnv)
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return Repo{}, fmt.Errorf("provider %q: %s repo create failed: %s (log in with: %s auth login %s)",
			t.cfg.Name, t.cfg.Auth.CLI, msg, t.cfg.Auth.CLI, t.cfg.Username)
	}
	return t.createdRepo(opts), nil
}

var tangledHeadlessEnv = []string{
	"NO_COLOR=1",
	"TANGLED_INTERACTIVE=never",
	"TANGLED_HYPERLINKS=never",
	"TANGLED_PAGER=cat",
	"TANGLED_DIFF_PAGER=cat",
	"TANGLED_CONFIG_ITEMS=ui.graphics=none",
	"GIT_TERMINAL_PROMPT=0",
}

func execTangledCLI(ctx context.Context, path string, args, env []string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Env = append(os.Environ(), env...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return stderr.Bytes(), err
	}
	return nil, nil
}

func authStatus(status int) int {
	if status == http.StatusUnauthorized {
		return http.StatusForbidden
	}
	return status
}
