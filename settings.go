package main

// Only the built-in page gets these functions. The page receives browser
// identifiers and display names. Profile choices and data stay in the importer.
const pageChild = `
    if (Services.prefs.getBoolPref("musor.home.enabled", true)) {
      if (event.type == "DOMDocElementInserted") {
        const win = this.contentWindow;
        for (const [fn, query] of [["MusorGetUI","Musor:GetUI"],["MusorSources","Musor:Sources"]]) {
          Cu.exportFunction(() => new win.Promise((resolve, reject) => {
            this.sendQuery(query).then(resolve, () => reject("Unavailable"));
          }), win, {defineAs:fn});
        }
        Cu.exportFunction(text => {
          if (typeof text !== "string" || text.length > 16000) return;
          this.sendAsyncMessage("Musor:SetUI", text);
        }, win, {defineAs:"MusorSetUI"});
        win.addEventListener("click", event => {
          if (!event.isTrusted || event.button !== 0 ||
              event.target?.id !== "bringData") return;
          const showHelp = () => win.document.getElementById("importHelp")?.removeAttribute("hidden");
          const source = event.target.getAttribute("data-source") || "";
          this.sendQuery("Musor:Import", source).then(opened => {
            if (!opened) showHelp();
          }).catch(showHelp);
        }, true);
      }
      return;
    }
`

const pageParent = `
    if (["Musor:GetUI","Musor:SetUI","Musor:Sources","Musor:Import"].includes(message.name)) {
      const source = this.manager.documentURI?.spec;
      if (!source || !/^about:(?:home|newtab)(?:[?#]|$)/.test(source) ||
          this.browsingContext !== this.browsingContext.top) return "";
      if (message.name === "Musor:Import" || message.name === "Musor:Sources") {
        const browser = this.browsingContext.top.embedderElement;
        const owner = browser?.ownerDocument?.defaultView;
        if (!browser || owner?.gBrowser?.selectedBrowser !== browser ||
            !Services.policies.isAllowed("profileImport") ||
            this.browsingContext.usePrivateBrowsing) return false;
        const {MigrationUtils} = ChromeUtils.importESModule(
          "moz-src:///browser/components/migration/MigrationUtils.sys.mjs"
        );
        const keys = MigrationUtils.availableMigratorKeys;
        if (message.name === "Musor:Sources") {
          const names = new Localization(["branding/brand.ftl","browser/migrationWizard.ftl"]);
          const found = await Promise.all(keys.map(async key => {
            try {
              if (!/^[a-z0-9-]+$/.test(key)) return null;
              const migrator = await MigrationUtils.getMigrator(key);
              if (!migrator?.enabled || migrator.startupOnlyMigrator ||
                  !(await migrator.hasPermissions())) return null;
              const label = await names.formatValue(migrator.constructor.displayNameL10nID);
              return label ? [key,label] : null;
            } catch {return null;}
          }));
          return JSON.stringify(found.filter(Boolean));
        }
        const choice = message.data;
        if (typeof choice !== "string" || (choice &&
            (!keys.includes(choice) || !/^[a-z0-9-]+$/.test(choice)))) return false;
        await MigrationUtils.showMigrationWizard(owner, {
          entrypoint: MigrationUtils.MIGRATION_ENTRYPOINTS.NEWTAB,
          tabModal: true, musorSource: choice
        });
        return true;
      }
      const key = "browser.newtabpage.musor.ui";
      if (message.name === "Musor:GetUI") {
        let saved;
        try { saved = JSON.parse(Services.prefs.getStringPref(key,"{}")); } catch {}
        if (!saved || typeof saved !== "object" || Array.isArray(saved)) saved = {};
        const captain = Services.prefs.getIntPref("musor.setup.captain",-1);
        if (!Number.isInteger(saved.crew) && [0,1,2].includes(captain)) saved.crew = captain;
        return JSON.stringify(saved);
      }
      if (typeof message.data !== "string" || message.data.length > 16000) return;
      const x = JSON.parse(message.data);
      if (!x || !["plum","rose","slate","riot"].includes(x.theme) ||
          typeof x.art !== "boolean" || typeof x.time !== "boolean" ||
          !Array.isArray(x.links) || x.links.length > 6 ||
          !x.links.every(a => Array.isArray(a) && a.length === 2 &&
            typeof a[0] === "string" && a[0].length <= 18 &&
            typeof a[1] === "string" && a[1].length <= 4096 &&
            /^https?:\/\//i.test(a[1]))) return;
      Services.prefs.setStringPref(key, JSON.stringify({
        theme:x.theme, art:x.art, time:x.time, links:x.links,
        tone:["classic","hype","roast"].includes(x.tone) ? x.tone : "classic",
        askFirst:x.askFirst === true, twelve:x.twelve === true,
        peak:x.peak !== false, onboarded:x.onboarded === true,
        crew:[0,1,2].includes(x.crew) ? x.crew : 1, edition:5, rotate:x.rotate === true
      }));
      Services.prefs.setBoolPref("musor.theme.pink", x.theme === "riot");
      return;
    }
`
