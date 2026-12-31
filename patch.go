package main

import (
	"archive/zip"
	"bytes"
	"embed"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

//go:embed skin icons defaults.js policies.json ublock.xpi release-key.asc notices
var resources embed.FS

func asset(name string) []byte {
	b, e := resources.ReadFile(name)
	if e != nil {
		panic(e)
	}
	return b
}
func put(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return os.WriteFile(path, b, 0600)
}

// Mozilla's optimized JAR has the central directory at offset four.
// Present a copy of it at the end for archive/zip. File offsets stay intact.
func readArchive(path string) (*zip.Reader, error) {
	b, e := os.ReadFile(path)
	if e != nil {
		return nil, e
	}
	n := len(b) - 22
	if n < 4 || string(b[n:n+4]) != "PK\x05\x06" {
		return nil, errors.New("unrecognised browser resource archive")
	}
	le := binary.LittleEndian
	if string(b[4:8]) == "PK\x01\x02" {
		end := 4 + int(le.Uint32(b[n+12:]))
		if end > n {
			return nil, errors.New("invalid resource directory")
		}
		tail := append([]byte{}, b[n:]...)
		le.PutUint32(tail[16:], uint32(n))
		b = append(b[:n], b[4:end]...)
		b = append(b, tail...)
	}
	return zip.NewReader(bytes.NewReader(b), int64(len(b)))
}

type edit func([]byte) ([]byte, error)

func replace(b []byte) edit { return func(_ []byte) ([]byte, error) { return b, nil } }
func apply(path string, changes map[string]edit, extra map[string][]byte) error {
	src, e := readArchive(path)
	if e != nil {
		return e
	}
	f, e := os.Create(path + ".musor")
	if e != nil {
		return e
	}
	defer f.Close()
	z := zip.NewWriter(f)
	write := func(name string, data []byte) error {
		w, e := z.Create(name)
		if e != nil {
			return e
		}
		_, e = w.Write(data)
		return e
	}
	for _, old := range src.File {
		if edit, ok := changes[old.Name]; ok {
			r, e := old.Open()
			if e != nil {
				return e
			}
			b, e := io.ReadAll(r)
			r.Close()
			if e != nil {
				return e
			}
			b, e = edit(b)
			if e != nil {
				return fmt.Errorf("%s: %w", old.Name, e)
			}
			if e = write(old.Name, b); e != nil {
				return e
			}
			delete(changes, old.Name)
		} else if e := z.Copy(old); e != nil {
			return e
		}
	}
	for name := range changes {
		return fmt.Errorf("upstream resource changed: %s", name)
	}
	for n, b := range extra {
		if e := write(n, b); e != nil {
			return e
		}
	}
	if e = z.Close(); e != nil {
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(path+".musor", path)
}
func substitutions(pairs ...string) edit {
	return func(b []byte) ([]byte, error) {
		s := strings.ReplaceAll(string(b), "\r\n", "\n")
		for i := 0; i < len(pairs); i += 2 {
			if !strings.Contains(s, pairs[i]) {
				return nil, fmt.Errorf("missing expected text %q", pairs[i])
			}
			s = strings.ReplaceAll(s, pairs[i], pairs[i+1])
		}
		return []byte(s), nil
	}
}

const ui = "chrome/browser/content/browser/"
const brand = "chrome/browser/content/branding/"
const target = "resource:///chrome/browser/content/browser/musor14/"

func skin(app string) error {
	changes := map[string]edit{
		"localization/en-US/branding/brand.ftl": replace([]byte(`-brand-shorter-name = Musor
-brand-short-name = Musor
-brand-shortcut-name = Musor Browser
-brand-full-name = Musor Browser
-brand-product-name = Musor
-vendor-short-name = Mozilla
trademarkInfo = Musor is an independent customisation. Mozilla, the athletes and their teams do not endorse it.
`)),
		"chrome/en-US/locale/branding/brand.properties": replace([]byte("brandShorterName=Musor\nbrandShortName=Musor\nbrandFullName=Musor Browser\n")),
		"actors/AboutNewTabChild.sys.mjs":               substitutions("async handleEvent(event) {", "async handleEvent(event) {"+pageChild),
		"actors/AboutNewTabParent.sys.mjs":              substitutions("async receiveMessage(message) {", "async receiveMessage(message) {"+pageParent),
		// The toolkit defaults directory loads BEFORE these browser prefs.
		// Put our overrides after the stock assignments in the same file.
		"defaults/preferences/firefox.js": func(b []byte) ([]byte, error) {
			return append(append(b, '\n'), asset("defaults.js")...), nil
		},
		// A profile upgraded from previous versions can carry a serialized
		// Activity Stream page. Never use it to satisfy Musor home requests,
		// even if a user pref re-enables the upstream startup cache.
		"modules/AboutNewTabRedirector.sys.mjs": substitutions(
			"get defaultURL() {", "get defaultURL() {\n    if (Services.prefs.getBoolPref(\"musor.home.enabled\", true)) return \""+target+"index.html\";",
			"let cacheChannel = AboutHomeStartupCacheChild.maybeGetCachedPageChannel(",
			`let cacheChannel = !Services.prefs.getBoolPref("musor.home.enabled", true) &&
        AboutHomeStartupCacheChild.maybeGetCachedPageChannel(`),
		// Preselect the requested browser, leaving profile selection and
		// confirmation in the standard import dialog.
		ui + "migration/migration-dialog-window.js": substitutions(
			"this._wiz.requestState();", `if (args.options?.musorSource) {
          this._wiz.setAttribute("musor-source", args.options.musorSource);
        }
        this._wiz.requestState();`),
		ui + "migration/migration-wizard.mjs": substitutions(
			"#onShowingSelection(state) {", `#onShowingSelection(state) {
    const requested = this.getAttribute("musor-source");
    if (requested) {
      this.removeAttribute("musor-source");
      if (state.migrators.some(m => m.key === requested)) {
        state = { ...state, migratorKey: requested, showImportAll: false };
      }
    }`),
		ui + "urlbar/SearchModeSwitcher.mjs": substitutions(
			".filter(engine => !engine.hideOneOffButton);", ".filter(engine => !engine.hideOneOffButton && engine.name === 'DuckDuckGo');",
			"let openSearchEngines = browser", "let openSearchEngines = false && browser"),
		ui + "browser.xhtml":                                     substitutions("</head>", `<link rel="stylesheet" href="chrome://browser/content/musor14/chrome.css" /></head>`),
		ui + "preferences/preferences.js":                        substitutions(`"defaultBrowserHome",`, "", `"homepage", "home"`, `"homepage"`, `"defaultBrowserSync",`, "", `"permissions", "dataCollection"`, `"permissions"`, `"support", "newsletter"`, `"support"`, `NimbusFeatures.moreFromMozilla.getVariable("enabled")`, "false"),
		"localization/en-US/browser/preferences/preferences.ftl": substitutions("Your browser is being managed by your organization.", "Browser policies are active. View managed settings."),
		brand + "aboutDialog.css": func(b []byte) ([]byte, error) {
			return append(b, []byte("\n#communityDesc,#communityExperimentalDesc,#contributeDesc,#contributeDescReferrals{display:none!important} #aboutDialogContainer{background:#180f25!important}\n")...), nil
		},
		"localization/en-US/browser/aboutDialog.ftl":              substitutions("Updates disabled by your organization", "Musor checks for engine updates on launch"),
		brand + "about-logo.svg":                                  replace(asset("skin/mark.svg")),
		brand + "about-wordmark.svg":                              replace(asset("skin/wordmark.svg")),
		brand + "firefox-wordmark.svg":                            replace(asset("skin/wordmark.svg")),
		"chrome/browser/skin/classic/browser/sidebar/firefox.svg": replace(asset("skin/mark.svg")),
	}
	for _, suffix := range []string{"", "-private"} {
		changes[brand+"about-logo"+suffix+".png"] = replace(asset("icons/192.png"))
		changes[brand+"about-logo"+suffix+"@2x.png"] = replace(asset("icons/384.png"))
	}
	for _, size := range []string{"16", "32", "48", "64", "128"} {
		b := asset("icons/" + size + ".png")
		changes[brand+"icon"+size+".png"] = replace(b)
		if e := put(filepath.Join(app, "browser/chrome/icons/default/default"+size+".png"), b); e != nil {
			return e
		}
	}
	extra := map[string][]byte{}
	files, _ := resources.ReadDir("skin")
	for _, f := range files {
		b := asset("skin/" + f.Name())
		if f.Name() == "index.html" {
			b = bytes.ReplaceAll(b, []byte(`href="`), []byte(`href="`+target))
			b = bytes.ReplaceAll(b, []byte(`src="`), []byte(`src="`+target))
		}
		extra[ui+"musor14/"+f.Name()] = b
	}
	if e := apply(filepath.Join(app, "browser/omni.ja"), changes, extra); e != nil {
		return e
	}
	// Filter the catalogue as it is loaded or refreshed. Reject direct engine
	// additions with either provider's name or a matching submission host too.
	search := substitutions(
		`return this.#engineSelector.fetchEngineConfiguration(`, `const musorConfig = await this.#engineSelector.fetchEngineConfiguration(`,
		"searchEngineSelectorProperties\n    );\n  }\n\n  #setDefaultFromSelector", `searchEngineSelectorProperties
    );
    const preferred = musorConfig.engines.find(e => e.identifier === "ddg" || e.name === "DuckDuckGo");
    if (!preferred) throw new Error("DuckDuckGo is missing from the search catalogue");
    const engines = [preferred];
    return { ...musorConfig, engines, appDefaultEngineId: preferred.identifier, appPrivateDefaultEngineId: preferred.identifier };
  }

  #setDefaultFromSelector`,
		`#engineMatchesIgnoreLists(engine) {`, `#engineMatchesIgnoreLists(engine) {
    const host = engine.searchURLWithNoTerms.asciiHost.toLowerCase().replace(/\.$/, "");
    if (/^(?:google|bing|microsoft bing)(?: search)?$/i.test(engine.name.trim()) ||
        /(^|\.)(?:bing\.com|google\.(?:[a-z]{2,3}|(?:co|com)\.[a-z]{2}))$/.test(host)) return true;`)
	return apply(filepath.Join(app, "omni.ja"), map[string]edit{"moz-src/toolkit/components/search/SearchService.sys.mjs": search,
		"moz-src/browser/components/urlbar/UrlbarProviderSearchSuggestions.sys.mjs": substitutions(
			"_allowSuggestions(queryContext) {", `_allowSuggestions(queryContext) {
    // Keep native form-history completions without contacting search providers.
    if (queryContext.sapName === "urlbar" && !queryContext.isPrivate &&
        lazy.UrlbarPrefs.get("suggest.history") && lazy.UrlbarPrefs.get("suggest.recentsearches"))
      return true;`,
			"if (queryContext.prohibitRemoteResults) {", "if (queryContext.prohibitRemoteResults || !lazy.UrlbarPrefs.get(\"browser.search.suggest.enabled\")) {"),

		"localization/en-US/toolkit/branding/brandings.ftl": func(b []byte) ([]byte, error) {
			return []byte(strings.NewReplacer("Firefox Home", "Musor Home", "Firefox Suggest", "Musor Suggest", "Firefox View", "Musor View", "Firefox Screenshots", "Musor Screenshots", "Firefox Translations", "Musor Translations", "Firefox Labs", "Musor Labs").Replace(string(b))), nil
		}}, nil)
}
func configure(app, root string) error {
	p := filepath.ToSlash(filepath.Join(root, "ublock.xpi"))
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	uri := (&url.URL{Scheme: "file", Path: p}).String()
	data := bytes.ReplaceAll(asset("policies.json"), []byte("UBLOCK_PACKAGE"), []byte(uri))
	if !json.Valid(data) {
		return errors.New("invalid policy configuration")
	}
	prefs := []byte("// Musor installer choices.\n")
	if setupCaptain != "" {
		prefs = append(prefs, []byte(`pref("musor.setup.captain",`+setupCaptain+");\n")...)
	}
	for file, b := range map[string][]byte{
		"distribution/policies.json": data, "distribution/distribution.ini": []byte("[Global]\nid=musor\nversion=1.4\nabout=Musor Browser\n"),
		"defaults/pref/musor.js": prefs,
	} {
		if err := put(filepath.Join(app, file), b); err != nil {
			return err
		}
	}
	return nil
}
