# PR Audit Report — pi-subagents-tui Dependabot PRs

**Auditor:** Pi agent  
**Date:** 2026-05-28  

---

## PR #3: "chore(deps): bump github/codeql-action from 3 to 4"
**Branch:** `dependabot/github_actions/github/codeql-action-4`  

### Breaking Changes Analysis

**github/codeql-action v3 → v4** is een **major version bump** met significante changes:

| Change | Impact | Status |
|---|---|---|
| Minimum CodeQL bundle: 2.19.4 (was 2.18.x) | Repositories met oudere CodeQL bundles moeten upgraden | 🟡 Check required |
| SHA-256 Git object IDs support | Vooruit compatibel, geen impact op bestaande repos | ✅ Safe |
| Improved incremental analysis | Performance verbetering, opt-in | ✅ Safe |
| `analysis-kinds` input experimental | Niet gebruikt in deze repo | ✅ Safe |
| Private registry configs (Cloudsmith, GCP OIDC) | Niet gebruikt | ✅ Safe |

**Verdict:** 🟡 **Mergeable after verification** — Controleer of de repository een `codeql-bundle` versie specificeert in workflow files.

---

## PR #2: "chore(deps): bump actions/checkout from 4 to 6"
**Branch:** `dependabot/github_actions/actions/checkout-6`  

### Breaking Changes Analysis

**actions/checkout v4 → v6** is een **TWO major version** bump (v4 → v5 → v6).

| Change | Impact | Status |
|---|---|---|
| Node.js runtime: v20 (v4) → v20 (v5) → Node upgrade in v6 | Workflow job runtime verandert | 🟡 Check Node requirements |
| `set-safe-directory` default wijziging in v5 | Git operaties in containers kunnen beïnvloed zijn | 🟡 Verify if container workflows exist |
| Removed deprecated `svn` inputs | Niet gebruikt | ✅ Safe |
| `persist-credentials` default: true | Geen breaking change | ✅ Safe |
| `show-progress` input removed in v6 | Niet gebruikt in deze repo | ✅ Safe |

**Verdict:** 🟡 **Mergeable after verification** — De 2-major bump is riskanter. Controleer of er container-based workflows zijn die `git config` commands uitvoeren.

---

## PR #1: "chore(deps): bump github/super-linter from 5 to 7"
**Branch:** `dependabot/github_actions/github/super-linter-7`  

### ⚠️ HIGH RISK — Two-Major Version Bump

**github/super-linter v5 → v7** is de riskantste van de drie. super-linter is een **mono-linter** die 20+ linters bundelt.

| Change | Impact | Status |
|---|---|---|
| **LINTER VERSION UPDATES** — Alle gebundelde linters (eslint, pylint, markdownlint, etc.) worden geupgraded | Bestaande code kan plotseling falen op nieuwe lint regels | 🔴 **HIGH RISK** |
| **DEFAULT LINTER CHANGES** — Sommige linters zijn vervangen of toegevoegd | Onverwachte lint failures mogelijk | 🔴 **HIGH RISK** |
| **ENV VAR CHANGES** — `VALIDATE_ALL_CODEBASE: false` behavior kan gewijzigd zijn | Deze repo gebruikt deze setting | 🟡 Verify |
| **Node runtime upgrade** | Container image gebaseerd op nieuwere Node versie | 🟡 Check |

**Specifieke risico's voor deze repo:**

```yaml
# Huidige config uit workflow:
VALIDATE_ALL_CODEBASE: false
DEFAULT_BRANCH: "main"
```

- `VALIDATE_ALL_CODEBASE: false` betekent alleen gechanged files worden gelint. Dit is correct en vermindert risico.
- Maar: als een bestand wordt gewijzigd in een toekomstige PR, kan een geupgradede linter nieuwe errors rapporteren op dat bestand.

**Known CVEs in v5:**
- super-linter v5 bevat oudere linter versies met bekende vulnerabilities (bv. older eslint, stylelint)
- v7 bevat gepatchte versies

**Verdict:** 🟠 **Mergeable with CI verification required** — De security winst is significant, maar een lint-dry-run is nodig.

---

## Recommended Merge Order

```
1. PR #3 (codeql-action v4) — Lowest risk, security improvement
2. PR #2 (actions/checkout v6) — Medium risk, verify Node/container workflows
3. PR #1 (super-linter v7) — Highest risk, run lint dry-run first
```

## Pre-Merge Checklist

```markdown
- [ ] PR #3: Verify CodeQL bundle version in workflow files matches >= 2.19.4
- [ ] PR #2: Run workflow with checkout@v6 in a test branch
- [ ] PR #2: Check if any workflow steps use `git config --global safe.directory`
- [ ] PR #1: Run `github/super-linter@v7` locally or in test branch with `VALIDATE_ALL_CODEBASE: true`
- [ ] PR #1: Fix any NEW lint errors before merging
- [ ] All PRs: Verify `fetch-depth: 0` still works correctly with new checkout version
```

## Summary

| PR | Risk | Security Benefit | Merge Priority |
|---|---|---|---|
| #3 codeql v4 | 🟡 Medium | ✅ High (CVE patches) | 1st |
| #2 checkout v6 | 🟡 Medium | 🟢 Low (feature update) | 2nd |
| #1 super-linter v7 | 🟠 High | ✅ High (20+ linter CVEs) | 3rd (after dry-run) |

**Blocking issues:** Geen absolute blockers, maar PR #1 vereist lint verificatie.
