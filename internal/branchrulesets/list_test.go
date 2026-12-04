package branchrulesets

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/cli/go-gh/v2/pkg/repository"
	"github.com/google/go-github/v93/github"
	"github.com/srz-zumix/gh-rule-kit/internal/rulesetdetails"
	"github.com/srz-zumix/go-gh-extension/pkg/gh"
	"github.com/srz-zumix/go-gh-extension/pkg/gh/client"
)

type fixtureObject map[string]any

type fixtureRequest struct {
	path    string
	escaped string
	query   string
}

type fixtureAPI struct {
	t           *testing.T
	server      *httptest.Server
	listPages   map[string][][]fixtureObject
	details     map[string]map[int64]fixtureObject
	repos       map[string]fixtureObject
	branchPages []([]fixtureObject)
	fail        map[string]int
	requests    []fixtureRequest
}

func newFixtureAPI(t *testing.T) (*fixtureAPI, *gh.GitHubClient) {
	t.Helper()
	f := &fixtureAPI{
		t:         t,
		listPages: make(map[string][][]fixtureObject),
		details:   make(map[string]map[int64]fixtureObject),
		repos:     make(map[string]fixtureObject),
		fail:      make(map[string]int),
	}
	f.server = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.server.Close)
	baseURL := f.server.URL + "/"
	api, err := github.NewClient(github.WithHTTPClient(f.server.Client()), github.WithURLs(&baseURL, nil))
	if err != nil {
		t.Fatal(err)
	}
	g, err := client.NewClient(api)
	if err != nil {
		t.Fatal(err)
	}
	return f, g
}

func (f *fixtureAPI) serve(w http.ResponseWriter, r *http.Request) {
	f.requests = append(f.requests, fixtureRequest{r.URL.Path, r.URL.EscapedPath(), r.URL.RawQuery})
	key := r.URL.Path
	if page := r.URL.Query().Get("page"); page != "" {
		key += "?page=" + page
	}
	if status, ok := f.fail[key]; ok {
		http.Error(w, "fixture API error", status)
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 || parts[0] != "repos" {
		http.NotFound(w, r)
		return
	}
	repo := parts[1] + "/" + parts[2]
	w.Header().Set("Content-Type", "application/json")
	switch {
	case len(parts) == 3:
		if object, ok := f.repos[repo]; ok {
			_ = json.NewEncoder(w).Encode(object)
			return
		}
	case len(parts) == 4 && parts[3] == "rulesets":
		f.writePage(w, r, f.listPages[repo])
		return
	case len(parts) == 5 && parts[3] == "rulesets":
		id, err := strconv.ParseInt(parts[4], 10, 64)
		if err == nil {
			if object, ok := f.details[repo][id]; ok {
				_ = json.NewEncoder(w).Encode(object)
				return
			}
		}
	case len(parts) >= 6 && parts[3] == "rules" && parts[4] == "branches":
		f.writePage(w, r, f.branchPages)
		return
	}
	http.NotFound(w, r)
}

func (f *fixtureAPI) writePage(w http.ResponseWriter, r *http.Request, pages [][]fixtureObject) {
	page := 1
	if value := r.URL.Query().Get("page"); value != "" {
		page, _ = strconv.Atoi(value)
	}
	if page < 1 || page > len(pages) {
		_, _ = fmt.Fprint(w, "[]")
		return
	}
	if page < len(pages) {
		w.Header().Set("Link", fmt.Sprintf(`<http://%s%s?page=%d>; rel="next"`, r.Host, r.URL.EscapedPath(), page+1))
	}
	_ = json.NewEncoder(w).Encode(pages[page-1])
}

func (f *fixtureAPI) add(repo string, detail fixtureObject, page int) {
	if f.details[repo] == nil {
		f.details[repo] = make(map[int64]fixtureObject)
	}
	id := detail["id"].(int64)
	f.details[repo][id] = detail
	if page == 0 {
		return
	}
	for len(f.listPages[repo]) < page {
		f.listPages[repo] = append(f.listPages[repo], []fixtureObject{})
	}
	summary := fixtureObject{}
	for _, field := range []string{"id", "name", "target", "source", "source_type", "enforcement"} {
		if value, ok := detail[field]; ok {
			summary[field] = value
		}
	}
	f.listPages[repo][page-1] = append(f.listPages[repo][page-1], summary)
}

func (f *fixtureAPI) count(path string) int {
	count := 0
	for _, request := range f.requests {
		if request.path == path {
			count++
		}
	}
	return count
}

func fixtureRuleset(id int64, target, enforcement, sourceType, source string, rules any) fixtureObject {
	return fixtureObject{
		"id": id, "name": fmt.Sprintf("fixture-%d", id), "target": target,
		"enforcement": enforcement, "source_type": sourceType, "source": source, "rules": rules,
	}
}

func withRef(ruleset fixtureObject, include, exclude []string) fixtureObject {
	ruleset["conditions"] = fixtureObject{"ref_name": fixtureObject{"include": include, "exclude": exclude}}
	return ruleset
}

func fixtureRule(id int64, sourceType, source string) fixtureObject {
	return fixtureObject{"type": "future_rule", "ruleset_id": id, "ruleset_source_type": sourceType, "ruleset_source": source}
}

func rulesetIDs(results Results) []int64 {
	ids := make([]int64, 0, len(results.Summaries))
	for _, result := range results.Summaries {
		ids = append(ids, result.GetID())
	}
	return ids
}

func TestListCombinesActiveAndCandidateRulesets(t *testing.T) {
	f, client := newFixtureAPI(t)
	repo := repository.Repository{Owner: "fixture-org", Name: "fixture-repo"}
	repoSource := "fixture-org/fixture-repo"
	f.repos[repoSource] = fixtureObject{"fork": false, "default_branch": "main"}
	creation := []fixtureObject{{"type": "creation"}}
	all := []string{"~ALL"}
	none := []string{}
	f.add(repoSource, withRef(fixtureRuleset(1, "branch", "active", "Repository", repoSource, creation), all, all), 1)
	f.add(repoSource, withRef(fixtureRuleset(2, "branch", "active", "Repository", repoSource, creation), all, none), 1)
	f.add(repoSource, withRef(fixtureRuleset(3, "branch", "active", "Repository", repoSource, []fixtureObject{}), []string{"refs/heads/feature/**/*"}, []string{"~DEFAULT_BRANCH"}), 1)
	f.add(repoSource, withRef(fixtureRuleset(4, "branch", "evaluate", "Repository", repoSource, creation), []string{"refs/heads/feature/**/*"}, none), 1)
	f.add(repoSource, withRef(fixtureRuleset(5, "branch", "disabled", "Repository", repoSource, creation), all, []string{"refs/heads/feature/**/*"}), 1)
	f.add(repoSource, fixtureRuleset(6, "push", "active", "Repository", repoSource, []fixtureObject{{"type": "file_extension_restriction", "parameters": fixtureObject{"restricted_file_extensions": []string{".fixture"}}}}), 1)
	f.add(repoSource, fixtureRuleset(7, "tag", "active", "Repository", repoSource, creation), 2)
	f.add(repoSource, withRef(fixtureRuleset(8, "branch", "active", "Organization", "fixture-org", creation), all, none), 2)
	f.add(repoSource, withRef(fixtureRuleset(10, "branch", "active", "Repository", repoSource, creation), all, none), 2)
	f.add(repoSource, withRef(fixtureRuleset(11, "branch", "active", "Repository", repoSource, []fixtureObject{{"type": "future_rule"}}), all, none), 2)
	f.add(repoSource, withRef(fixtureRuleset(12, "branch", "disabled", "Repository", repoSource, creation), all, none), 2)
	f.add(repoSource, withRef(fixtureRuleset(13, "branch", "active", "Enterprise", "fixture-enterprise", creation), all, none), 2)
	unlisted := withRef(fixtureRuleset(9, "branch", "active", "Repository", repoSource, creation), all, none)
	delete(unlisted, "source")
	delete(unlisted, "source_type")
	f.add(repoSource, unlisted, 0)
	f.branchPages = [][]fixtureObject{
		{fixtureRule(1, "Repository", repoSource), fixtureRule(8, "Organization", "fixture-org"), fixtureRule(13, "Enterprise", "fixture-enterprise")},
		{fixtureRule(1, "Repository", repoSource), fixtureRule(9, "Repository", repoSource), {"type": "future_rule", "ruleset_id": int64(10)}},
	}

	results, err := List(t.Context(), client, repo, Options{Branch: "feature/nested/tool", Enforcement: []string{"all"}, IncludesParent: true})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := rulesetIDs(results), []int64{1, 3, 4, 6, 8, 10, 12, 13, 9}; !slices.Equal(got, want) {
		t.Fatalf("ruleset IDs = %v, want %v", got, want)
	}
	if len(results.Details) != len(results.Summaries) {
		t.Fatalf("details and summaries have different lengths")
	}
	if results.Summaries[len(results.Summaries)-1].Source != repoSource ||
		results.Details[len(results.Details)-1].Source != repoSource ||
		results.Summaries[len(results.Summaries)-1].Rules != nil {
		t.Fatalf("unlisted ruleset metadata or summary shape is wrong: %+v", results.Summaries[len(results.Summaries)-1])
	}
	if f.count("/repos/fixture-org/fixture-repo") != 1 {
		t.Fatalf("fork and default branch metadata were not reused: %+v", f.requests)
	}
	if f.count("/repos/fixture-org/fixture-repo/rulesets/1") != 1 {
		t.Fatalf("duplicate active rules triggered extra detail requests: %+v", f.requests)
	}
	if f.count("/repos/fixture-org/fixture-repo/rulesets/7") != 0 {
		t.Fatalf("tag ruleset should not be fetched: %+v", f.requests)
	}
	if len(f.branchPages) != 2 || f.count("/repos/fixture-org/fixture-repo/rules/branches/feature/nested/tool") != 2 {
		t.Fatalf("branch rules were not paginated: %+v", f.requests)
	}
	for _, request := range f.requests {
		if strings.Contains(request.path, "/rules/branches/") &&
			!strings.HasSuffix(request.escaped, "/feature%2Fnested%2Ftool") {
			t.Errorf("branch path is not escaped: %s", request.escaped)
		}
	}
	selected, err := rulesetdetails.Select(results.Details, []string{"file_extension_restriction"})
	if err != nil {
		t.Fatal(err)
	}
	if !selected[3].Rules[0].Configured || !strings.Contains(string(selected[3].Rules[0].Parameters), ".fixture") {
		t.Fatalf("push ruleset details were not reused: %+v", selected[3])
	}
}

func TestListExcludesParentsByActualSource(t *testing.T) {
	f, client := newFixtureAPI(t)
	repo := repository.Repository{Owner: "fixture-org", Name: "fork"}
	repoSource := "fixture-org/fork"
	creation := []fixtureObject{{"type": "creation"}}
	f.add(repoSource, withRef(fixtureRuleset(1, "branch", "active", "Repository", repoSource, creation), []string{"~ALL"}, []string{}), 1)
	f.add(repoSource, withRef(fixtureRuleset(2, "branch", "active", "Organization", "fixture-org", creation), []string{"~ALL"}, []string{}), 0)
	f.add(repoSource, withRef(fixtureRuleset(3, "branch", "active", "Repository", "upstream-org/root", creation), []string{"~ALL"}, []string{}), 0)
	f.add(repoSource, withRef(fixtureRuleset(4, "branch", "active", "Enterprise", "fixture-enterprise", creation), []string{"~ALL"}, []string{}), 0)
	f.branchPages = [][]fixtureObject{{
		fixtureRule(1, "Repository", repoSource),
		fixtureRule(2, "Organization", "fixture-org"),
		fixtureRule(3, "Repository", "upstream-org/root"),
		fixtureRule(4, "Enterprise", "fixture-enterprise"),
	}}

	results, err := List(t.Context(), client, repo, Options{Branch: "main"})
	if err != nil {
		t.Fatal(err)
	}
	if got := rulesetIDs(results); !slices.Equal(got, []int64{1}) {
		t.Fatalf("ruleset IDs = %v, want [1]", got)
	}
	if f.count("/repos/fixture-org/fork") != 0 || f.count("/repos/upstream-org/root/rulesets") != 0 {
		t.Fatalf("fork metadata or root rulesets were requested when parents are excluded: %+v", f.requests)
	}
	for _, id := range []int{2, 3, 4} {
		if f.count(fmt.Sprintf("/repos/fixture-org/fork/rulesets/%d", id)) != 0 {
			t.Errorf("excluded inherited ruleset %d was requested: %+v", id, f.requests)
		}
	}
}

func TestListUnlistedActiveInheritedRulesetInaccessible(t *testing.T) {
	f, client := newFixtureAPI(t)
	repo := repository.Repository{Owner: "fixture-org", Name: "repo"}
	f.repos["fixture-org/repo"] = fixtureObject{"fork": false}
	f.branchPages = [][]fixtureObject{{fixtureRule(2, "Organization", "fixture-org")}}

	_, err := List(t.Context(), client, repo, Options{Branch: "main", IncludesParent: true})
	if err == nil || !strings.Contains(err.Error(), "get ruleset 2 in fixture-org/repo") {
		t.Fatalf("List() error = %v, want inaccessible inherited ruleset error", err)
	}
}

func TestListUnlistedActiveInheritedRuleset(t *testing.T) {
	f, client := newFixtureAPI(t)
	repo := repository.Repository{Owner: "fixture-org", Name: "repo"}
	f.repos["fixture-org/repo"] = fixtureObject{"fork": false}
	detail := withRef(fixtureRuleset(4, "branch", "active", "Organization", "fixture-org", []fixtureObject{{"type": "creation"}}), []string{"~ALL"}, []string{})
	detail["conditions"].(fixtureObject)["repository_name"] = fixtureObject{"include": []string{"~ALL"}, "exclude": []string{}}
	f.add("fixture-org/repo", detail, 0)
	f.branchPages = [][]fixtureObject{{fixtureRule(4, "Organization", "fixture-org")}}

	results, err := List(t.Context(), client, repo, Options{Branch: "main", IncludesParent: true})
	if err != nil || !slices.Equal(rulesetIDs(results), []int64{4}) {
		t.Fatalf("results = %+v, error %v", results, err)
	}
}

func TestListForkRootPushRulesets(t *testing.T) {
	f, client := newFixtureAPI(t)
	repo := repository.Repository{Owner: "fork-org", Name: "fork"}
	fork := "fork-org/fork"
	root := "root-org/root"
	f.repos[fork] = fixtureObject{
		"fork": true, "default_branch": "main",
		"parent": fixtureObject{"full_name": "middle-org/middle"},
		"source": fixtureObject{"name": "root", "owner": fixtureObject{"login": "root-org"}},
	}
	creation := []fixtureObject{{"type": "creation"}}
	f.add(fork, withRef(fixtureRuleset(1, "branch", "active", "Repository", fork, creation), []string{"~ALL"}, []string{}), 1)
	push := fixtureRuleset(20, "push", "active", "Repository", root, []fixtureObject{{
		"type": "file_extension_restriction", "parameters": fixtureObject{"restricted_file_extensions": []string{".fixture"}},
	}})
	f.add(fork, push, 1)
	delete(f.details[fork], int64(20))
	f.add(root, push, 1)
	f.add(root, fixtureRuleset(21, "push", "active", "Organization", "root-org", creation), 1)
	f.add(root, fixtureRuleset(22, "branch", "active", "Repository", root, creation), 1)
	f.add(root, fixtureRuleset(23, "tag", "active", "Repository", root, creation), 1)
	f.branchPages = [][]fixtureObject{{fixtureRule(1, "Repository", fork)}}

	results, err := List(t.Context(), client, repo, Options{Branch: "main", IncludesParent: true})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := rulesetIDs(results), []int64{1, 20, 21}; !slices.Equal(got, want) {
		t.Fatalf("ruleset IDs = %v, want %v", got, want)
	}
	if f.count("/repos/fork-org/fork/rulesets/20") != 0 || f.count("/repos/root-org/root/rulesets/20") != 1 {
		t.Fatalf("fork root detail context was not used: %+v", f.requests)
	}
	if f.count("/repos/root-org/root/rulesets/22") != 0 || f.count("/repos/root-org/root/rulesets/23") != 0 {
		t.Fatalf("fork root branch/tag rulesets were fetched: %+v", f.requests)
	}
	selected, err := rulesetdetails.Select(results.Details, []string{"file_extension_restriction"})
	if err != nil || !selected[1].Rules[0].Configured {
		t.Fatalf("root push rule details = %+v, error %v", selected, err)
	}
}

func TestListForkParentTraversal(t *testing.T) {
	f, client := newFixtureAPI(t)
	repo := repository.Repository{Owner: "fork-org", Name: "fork"}
	f.repos["fork-org/fork"] = fixtureObject{"fork": true, "parent": fixtureObject{"full_name": "middle-org/middle"}}
	f.repos["middle-org/middle"] = fixtureObject{"fork": true, "parent": fixtureObject{"full_name": "root-org/root"}}
	f.repos["root-org/root"] = fixtureObject{"fork": false}
	f.add("root-org/root", fixtureRuleset(20, "push", "active", "Repository", "root-org/root", []fixtureObject{}), 1)

	results, err := List(t.Context(), client, repo, Options{Branch: "main", IncludesParent: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := rulesetIDs(results); !slices.Equal(got, []int64{20}) {
		t.Fatalf("ruleset IDs = %v, want [20]", got)
	}
	if f.count("/repos/middle-org/middle") != 1 || f.count("/repos/root-org/root") != 1 {
		t.Fatalf("fork parent chain not traversed: %+v", f.requests)
	}
}

func TestListForkRootErrors(t *testing.T) {
	tests := []struct {
		name string
		repo fixtureObject
		fail map[string]int
		want string
	}{
		{"missing fork status", fixtureObject{}, nil, "has no fork status"},
		{"missing parent and source", fixtureObject{"fork": true}, nil, "identify fork parent"},
		{"parent cycle", fixtureObject{"fork": true, "parent": fixtureObject{"full_name": "fork-org/fork"}}, nil, "form a cycle"},
		{"root inaccessible", fixtureObject{"fork": true, "source": fixtureObject{"full_name": "root-org/root"}}, map[string]int{"/repos/root-org/root/rulesets": http.StatusForbidden}, "list fork root rulesets for root-org/root"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, client := newFixtureAPI(t)
			f.repos["fork-org/fork"] = tt.repo
			for path, status := range tt.fail {
				f.fail[path] = status
			}
			_, err := List(t.Context(), client, repository.Repository{Owner: "fork-org", Name: "fork"}, Options{Branch: "main", IncludesParent: true})
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("List() error = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestListSurfacesIncompleteResponses(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*fixtureAPI, fixtureObject)
		want   string
	}{
		{"missing rules", func(_ *fixtureAPI, d fixtureObject) { delete(d, "rules") }, "missing the rules array"},
		{"null rules", func(_ *fixtureAPI, d fixtureObject) { d["rules"] = nil }, "missing the rules array"},
		{"null rule", func(_ *fixtureAPI, d fixtureObject) { d["rules"] = []any{nil} }, "contains null"},
		{"missing rule type", func(_ *fixtureAPI, d fixtureObject) { d["rules"] = []fixtureObject{{}} }, "rule has no type"},
		{"missing conditions", func(_ *fixtureAPI, d fixtureObject) { delete(d, "conditions") }, "ref conditions are missing"},
		{"missing exclude", func(_ *fixtureAPI, d fixtureObject) {
			d["conditions"] = fixtureObject{"ref_name": fixtureObject{"include": []string{"~ALL"}}}
		}, `"exclude" is missing`},
		{"unknown condition", func(_ *fixtureAPI, d fixtureObject) {
			d["conditions"].(fixtureObject)["future_selector"] = fixtureObject{"value": true}
		}, `unsupported ruleset condition "future_selector"`},
		{"bad pattern", func(_ *fixtureAPI, d fixtureObject) {
			d["conditions"] = fixtureObject{"ref_name": fixtureObject{"include": []string{"["}, "exclude": []string{}}}
		}, "invalid ref pattern"},
		{"missing source", func(f *fixtureAPI, d fixtureObject) {
			delete(d, "source")
			delete(f.listPages["fixture-org/repo"][0][0], "source")
		}, "source is missing"},
		{"unknown source type", func(f *fixtureAPI, d fixtureObject) {
			d["source_type"] = "FutureType"
			f.listPages["fixture-org/repo"][0][0]["source_type"] = "FutureType"
		}, "source type"},
		{"detail forbidden", func(f *fixtureAPI, _ fixtureObject) {
			f.fail["/repos/fixture-org/repo/rulesets/1"] = http.StatusForbidden
		}, "get ruleset 1 in fixture-org/repo"},
		{"missing default branch", func(f *fixtureAPI, d fixtureObject) {
			d["conditions"] = fixtureObject{"ref_name": fixtureObject{"include": []string{"~DEFAULT_BRANCH"}, "exclude": []string{}}}
			f.repos["fixture-org/repo"] = fixtureObject{"fork": false}
		}, "has no default branch"},
		{"unlisted active local inaccessible", func(f *fixtureAPI, _ fixtureObject) {
			f.branchPages = [][]fixtureObject{{fixtureRule(2, "Repository", "fixture-org/repo")}}
		}, "get ruleset 2 in fixture-org/repo"},
		{"unlisted active unknown source inaccessible", func(f *fixtureAPI, _ fixtureObject) {
			f.branchPages = [][]fixtureObject{{{"type": "future_rule", "ruleset_id": int64(2)}}}
		}, "get ruleset 2 in fixture-org/repo"},
		{"active rule without ID", func(f *fixtureAPI, _ fixtureObject) {
			f.branchPages = [][]fixtureObject{{{"type": "future_rule"}}}
		}, "no valid ruleset ID"},
		{"branch page failure", func(f *fixtureAPI, _ fixtureObject) {
			f.branchPages = [][]fixtureObject{{}, {}}
			f.fail["/repos/fixture-org/repo/rules/branches/main?page=2"] = http.StatusForbidden
		}, "list active rules for branch"},
		{"ruleset page failure", func(f *fixtureAPI, _ fixtureObject) {
			f.listPages["fixture-org/repo"] = append(f.listPages["fixture-org/repo"], []fixtureObject{})
			f.fail["/repos/fixture-org/repo/rulesets?page=2"] = http.StatusForbidden
		}, "list rulesets for fixture-org/repo"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, client := newFixtureAPI(t)
			repo := repository.Repository{Owner: "fixture-org", Name: "repo"}
			d := withRef(fixtureRuleset(1, "branch", "active", "Repository", "fixture-org/repo", []fixtureObject{}), []string{"~ALL"}, []string{})
			f.add("fixture-org/repo", d, 1)
			tt.modify(f, d)
			_, err := List(t.Context(), client, repo, Options{Branch: "main"})
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("List() error = %v, want error containing %q", err, tt.want)
			}
		})
	}
}

func TestListWithoutActiveDoesNotRequestBranchRules(t *testing.T) {
	f, client := newFixtureAPI(t)
	repo := repository.Repository{Owner: "fixture-org", Name: "repo"}
	f.add("fixture-org/repo", withRef(fixtureRuleset(1, "branch", "evaluate", "Repository", "fixture-org/repo", []fixtureObject{{"type": "creation"}}), []string{"~ALL"}, []string{}), 1)
	results, err := List(t.Context(), client, repo, Options{Branch: "main", Enforcement: []string{"evaluate"}})
	if err != nil || !slices.Equal(rulesetIDs(results), []int64{1}) {
		t.Fatalf("results = %+v, error %v", results, err)
	}
	if f.count("/repos/fixture-org/repo/rules/branches/main") != 0 {
		t.Fatalf("active branch API was called for evaluate-only selection: %+v", f.requests)
	}
}
