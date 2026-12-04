package main

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const helpDir = "../public/help"

var helpPages = []string{
	"docs.html",
	"commands.html",
	"agents.html",
	"troubleshooting.html",
}

func readHelpFile(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(helpDir, name)) // #nosec G304 -- fixed, repo-relative path
	require.NoError(t, err, name)
	return string(data)
}

func TestHelpBundleMatchesTheListedPages(t *testing.T) {
	entries, err := os.ReadDir(helpDir)
	require.NoError(t, err)

	var onDisk []string
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".html") {
			onDisk = append(onDisk, entry.Name())
		}
	}

	listed := append([]string(nil), helpPages...)
	sort.Strings(listed)
	sort.Strings(onDisk)
	require.Equal(t, listed, onDisk)
}

func TestHelpNavigationLinksEveryPageAndMarksItsOwn(t *testing.T) {
	active := regexp.MustCompile(`href="([a-z0-9-]+\.html)" class="active"`)
	for _, name := range helpPages {
		t.Run(name, func(t *testing.T) {
			body := readHelpFile(t, name)
			for _, target := range helpPages {
				require.Contains(t, body, `href="`+target+`"`, "%s does not link to %s", name, target)
			}

			marked := active.FindAllStringSubmatch(body, -1)
			require.Len(t, marked, 1, "%s must mark exactly one sidebar link active", name)
			require.Equal(t, name, marked[0][1])
		})
	}
}

func TestEveryHelpLinkResolves(t *testing.T) {
	pages := map[string]string{}
	ids := map[string]map[string]bool{}
	idPattern := regexp.MustCompile(`\sid="([^"]+)"`)
	for _, name := range helpPages {
		body := readHelpFile(t, name)
		pages[name] = body
		ids[name] = map[string]bool{}
		for _, m := range idPattern.FindAllStringSubmatch(body, -1) {
			ids[name][m[1]] = true
		}
	}

	href := regexp.MustCompile(`(?i)href\s*=\s*["']?([^"'\s>]*)`)
	link := regexp.MustCompile(`^([a-z0-9-]+\.html)?(?:#(.+))?$`)
	anchors := 0
	for _, from := range helpPages {
		for _, h := range href.FindAllStringSubmatch(pages[from], -1) {
			if h[1] == "styles.css" {
				continue
			}
			m := link.FindStringSubmatch(h[1])
			if m == nil || h[1] == "" {
				t.Errorf("%s has href %q; use page.html, page.html#id or #id", from, h[1])
				continue
			}
			target, anchor := m[1], m[2]
			if target == "" {
				target = from
			}
			if _, ok := pages[target]; !ok {
				t.Errorf("%s links to %s, which is not a page in the bundle", from, target)
				continue
			}
			if anchor == "" {
				continue
			}
			anchors++
			if !ids[target][anchor] {
				t.Errorf("%s links to %s#%s, which has no matching id", from, target, anchor)
			}
		}
	}
	require.NotZero(t, anchors, "no anchors were checked; the link pattern no longer matches the pages")
}

func TestCommandsPageDocumentsEverySubcommand(t *testing.T) {
	page := readHelpFile(t, "commands.html")
	for _, sub := range getAutocompleteData().SubCommands {
		require.Contains(t, page, "/"+commandTrigger+" "+sub.Trigger, "commands.html does not document %s", sub.Trigger)
		require.Contains(t, page, ` id="`+sub.Trigger+`"`, "commands.html has no section for %s", sub.Trigger)
		require.Contains(t, page, `href="#`+sub.Trigger+`"`, "commands.html's summary does not link to %s", sub.Trigger)
	}
}

func TestAgentsPagesDocumentEveryTool(t *testing.T) {
	stubMCP(t)
	p, _ := newMCPTestPlugin(t)
	listed, err := mcpSession(t, p, regularUserID).ListTools(context.Background(), nil)
	require.NoError(t, err)
	require.NotEmpty(t, listed.Tools)

	agents := readHelpFile(t, "agents.html")
	troubleshooting := readHelpFile(t, "troubleshooting.html")
	for _, tool := range listed.Tools {
		require.True(t, strings.HasPrefix(tool.Name, mcpToolPrefix), tool.Name)
		short := strings.TrimPrefix(tool.Name, mcpToolPrefix)
		require.Contains(t, agents, "<code>"+short+"</code>", "agents.html does not document %s", short)
		require.Contains(t, troubleshooting, tool.Name, "troubleshooting.html does not list %s", tool.Name)
	}
}

func TestOverviewDocumentsEverySetting(t *testing.T) {
	require.NotNil(t, manifest.SettingsSchema)
	page := readHelpFile(t, "docs.html")
	for _, setting := range manifest.SettingsSchema.Settings {
		require.Contains(t, page, "<code>"+setting.Key+"</code>", "docs.html does not document the %s setting", setting.Key)
		require.Contains(t, page, setting.DisplayName, "docs.html does not use the System Console name for %s", setting.Key)
	}
}

func TestUserFacingRepliesAreQuotedVerbatim(t *testing.T) {
	docs := readHelpFile(t, "commands.html") + readHelpFile(t, "troubleshooting.html")
	for _, reply := range []string{
		"`/" + commandTrigger + " hello` takes no arguments.",
		"Only signed-in, active users can run this command.",
		"Only active users can do this.",
		"Something went wrong. Try again, or ask a System Admin to check the server logs.",
		"Unknown subcommand. Run `/" + commandTrigger + " help` to see the subcommands.",
		"Failed to run the hello command",
		"Failed to answer the hello request",
		"MCP registration unavailable",
		"Offer tools to Agents is off.",
		"Not ready.",
	} {
		require.Contains(t, docs, reply)
	}
}

func TestSettingsHeaderLinksToTheDocs(t *testing.T) {
	require.NotNil(t, manifest.SettingsSchema)
	require.Contains(t, manifest.SettingsSchema.Header, "/plugins/"+manifest.Id+helpDocsPath)
}

func TestFirstSettingHelpTextLinksToTheDocsBecauseTheRedesignedConsoleHidesTheHeader(t *testing.T) {
	require.NotNil(t, manifest.SettingsSchema)
	require.NotEmpty(t, manifest.SettingsSchema.Settings)
	require.Contains(t, manifest.SettingsSchema.Settings[0].HelpText, "(/plugins/"+manifest.Id+helpDocsPath+")")
}

func TestHelpPagesAreSelfContained(t *testing.T) {
	banned := []struct {
		pattern *regexp.Regexp
		why     string
	}{
		{regexp.MustCompile(`(?i)<script`), "no scripts"},
		{regexp.MustCompile(`(?i)\son[a-z]+\s*=`), "no inline event handlers"},
		{regexp.MustCompile(`(?i)(src|href)\s*=\s*"(https?:)?//`), "no remote assets or absolute links"},
		{regexp.MustCompile(`(?i)@import|url\(`), "no imported stylesheets or remote assets"},
	}
	for _, name := range append(append([]string(nil), helpPages...), "styles.css") {
		body := readHelpFile(t, name)
		for _, b := range banned {
			if m := b.pattern.FindString(body); m != "" {
				t.Errorf("%s contains %q: %s", name, m, b.why)
			}
		}
	}
}

func TestUserFacingTextUsesNoEmDash(t *testing.T) {
	files := []string{"../plugin.json"}
	for _, name := range append(append([]string(nil), helpPages...), "styles.css") {
		files = append(files, filepath.Join(helpDir, name))
	}

	for _, file := range files {
		data, err := os.ReadFile(file) // #nosec G304 -- fixed, repo-relative paths
		require.NoError(t, err, file)
		for _, form := range []string{"—", "&mdash;", "&#8212;", "&#x2014;"} {
			if strings.Contains(string(data), form) {
				t.Errorf("%s contains an em dash (%s); use a comma, a colon, a period or parentheses", file, form)
			}
		}
	}
}
