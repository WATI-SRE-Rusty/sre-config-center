# Config Center UI Entry Redesign Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a high-fidelity static Config Center UI prototype that follows the approved entry redesign and renders realistic data extracted from the local `helmcharts` and `wati-terragrunt-services` repositories.

**Architecture:** Use a static HTML/CSS/JS prototype under `docs/prototypes/config-center-ui/` and generate fixture JSON from the local source repositories with a small Node script. The prototype loads those generated JSON files and renders `Overview`, `Workspace`, `Service Detail`, `Env Workspace`, and source-specific `View / Edit / Diff Preview` states without any backend dependency.

**Tech Stack:** Vanilla HTML, CSS, browser-side JavaScript, Node.js `fs`/`path`, Node `--test`, YAML parsing via `yaml`

---

### Task 1: Scaffold prototype app and fixture contract

**Files:**
- Create: `docs/prototypes/config-center-ui/index.html`
- Create: `docs/prototypes/config-center-ui/styles.css`
- Create: `docs/prototypes/config-center-ui/app.js`
- Create: `docs/prototypes/config-center-ui/data/.gitkeep`
- Create: `docs/prototypes/config-center-ui/README.md`
- Create: `package.json`

- [ ] **Step 1: Write the failing fixture contract test**

```js
// tests/scripts/generate-config-center-ui-fixtures.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';

test('generated fixtures expose overview and workspace entry points', () => {
  const overview = JSON.parse(fs.readFileSync('docs/prototypes/config-center-ui/data/overview.json', 'utf8'));
  const services = JSON.parse(fs.readFileSync('docs/prototypes/config-center-ui/data/services.json', 'utf8'));

  assert.equal(typeof overview.health.pendingRequests, 'number');
  assert.ok(Array.isArray(services.items));
  assert.ok(services.items.some((item) => item.name === 'cloud-api-waba-webhook'));
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `node --test tests/scripts/generate-config-center-ui-fixtures.test.mjs`
Expected: FAIL with `ENOENT` for `overview.json` and `services.json`

- [ ] **Step 3: Create the static prototype shell and package metadata**

```json
// package.json
{
  "name": "config-center-ui-prototype",
  "private": true,
  "type": "module",
  "scripts": {
    "generate:ui-fixtures": "node scripts/generate-config-center-ui-fixtures.mjs",
    "test": "node --test tests/scripts/*.test.mjs"
  },
  "dependencies": {
    "yaml": "^2.6.0"
  }
}
```

```html
<!-- docs/prototypes/config-center-ui/index.html -->
<!doctype html>
<html lang="en">
  <head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>Config Center Prototype</title>
    <link rel="stylesheet" href="./styles.css" />
  </head>
  <body>
    <div id="app"></div>
    <script type="module" src="./app.js"></script>
  </body>
</html>
```

```css
/* docs/prototypes/config-center-ui/styles.css */
:root {
  --bg: #edf3f9;
  --surface: #ffffff;
  --text: #17324d;
  --muted: #607084;
  --border: #dbe4ee;
  --primary: #17324d;
}

body {
  margin: 0;
  background: var(--bg);
  color: var(--text);
  font-family: Inter, ui-sans-serif, system-ui, sans-serif;
}

#app {
  min-height: 100vh;
}
```

```js
// docs/prototypes/config-center-ui/app.js
const app = document.querySelector('#app');

app.innerHTML = `
  <main class="app-shell">
    <aside class="sidebar"></aside>
    <section class="content">Config Center prototype loading…</section>
  </main>
`;
```

```md
<!-- docs/prototypes/config-center-ui/README.md -->
# Config Center UI Prototype

Static high-fidelity prototype for the entry redesign. Data is generated into `data/` from local source repositories before opening the page.
```

- [ ] **Step 4: Run test again to confirm it still fails for missing generated fixtures**

Run: `node --test tests/scripts/generate-config-center-ui-fixtures.test.mjs`
Expected: FAIL with `ENOENT` only for missing fixture JSON files

- [ ] **Step 5: Commit**

```bash
git add package.json docs/prototypes/config-center-ui/index.html docs/prototypes/config-center-ui/styles.css docs/prototypes/config-center-ui/app.js docs/prototypes/config-center-ui/data/.gitkeep docs/prototypes/config-center-ui/README.md tests/scripts/generate-config-center-ui-fixtures.test.mjs
git commit -m "feat: scaffold config center ui prototype"
```

### Task 2: Generate fixture JSON from local configuration repositories

**Files:**
- Create: `scripts/generate-config-center-ui-fixtures.mjs`
- Modify: `tests/scripts/generate-config-center-ui-fixtures.test.mjs`
- Create: `docs/prototypes/config-center-ui/data/overview.json`
- Create: `docs/prototypes/config-center-ui/data/services.json`
- Create: `docs/prototypes/config-center-ui/data/service-cloud-api-waba-webhook.json`
- Create: `docs/prototypes/config-center-ui/data/service-whatsapp_inbox.json`

- [ ] **Step 1: Expand the failing test to assert concrete extracted values**

```js
// tests/scripts/generate-config-center-ui-fixtures.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';

test('generated cloud run fixture uses real mt-dev config values', () => {
  const service = JSON.parse(fs.readFileSync('docs/prototypes/config-center-ui/data/service-cloud-api-waba-webhook.json', 'utf8'));
  const env = service.environments.dev.find((item) => item.name === 'mt-dev');

  assert.equal(env.sources.envVariables.values.DD_ENV, 'mt-dev');
  assert.equal(env.sources.secretVariables.items[0].name, 'CLARE_SECRET_KEY');
});

test('generated gke fixture includes helm section names from mt-qa', () => {
  const service = JSON.parse(fs.readFileSync('docs/prototypes/config-center-ui/data/service-whatsapp_inbox.json', 'utf8'));
  const env = service.environments.stage.find((item) => item.name === 'mt-qa');

  assert.ok(env.sources.helmSections.some((item) => item.name === 'configmap[whatsapp_inbox].data'));
  assert.ok(env.sources.helmSections.some((item) => item.name === 'configmap[common].data'));
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `node --test tests/scripts/generate-config-center-ui-fixtures.test.mjs`
Expected: FAIL because `service-cloud-api-waba-webhook.json` and `service-whatsapp_inbox.json` do not exist yet

- [ ] **Step 3: Implement the fixture generator**

```js
// scripts/generate-config-center-ui-fixtures.mjs
import fs from 'node:fs';
import path from 'node:path';
import YAML from 'yaml';

const ROOT = process.cwd();
const OUTPUT = path.join(ROOT, 'docs/prototypes/config-center-ui/data');
const TERRAGRUNT = '/Users/gx.yao/Desktop/WATI/Github/SRE/wati-terragrunt-services';
const HELM = '/Users/gx.yao/Desktop/WATI/Github/SRE/helmcharts';

function writeJson(name, value) {
  fs.mkdirSync(OUTPUT, { recursive: true });
  fs.writeFileSync(path.join(OUTPUT, name), JSON.stringify(value, null, 2));
}

function readJson(file) {
  return JSON.parse(fs.readFileSync(file, 'utf8'));
}

function readYaml(file) {
  return YAML.parse(fs.readFileSync(file, 'utf8'));
}

const cloudRunMtDev = readJson(path.join(TERRAGRUNT, 'config/cloud-api-waba-webhook/mt-dev.json'));
const helmMtQa = readYaml(path.join(HELM, 'values/wati-mt-latest/mt-qa.yaml'));

const cloudRunService = {
  name: 'cloud-api-waba-webhook',
  deploymentType: 'Cloud Run',
  owner: 'Core Platform',
  environments: {
    dev: [
      {
        name: 'mt-dev',
        sources: {
          envVariables: {
            values: Object.fromEntries(cloudRunMtDev.envs.map((item) => [item.name, item.value]))
          },
          secretVariables: {
            items: Object.values(cloudRunMtDev.envs_secret).map((item) => ({
              name: item.name,
              secret: item.value_source.secret_key_ref.secret,
              version: item.value_source.secret_key_ref.version
            }))
          }
        }
      }
    ],
    stage: [],
    prod: []
  }
};

const helmSections = (helmMtQa.configmap ?? []).map((item) => ({
  name: `configmap[${item.name}].data`,
  data: item.data ?? {}
}));

const gkeService = {
  name: 'whatsapp_inbox',
  deploymentType: 'GKE',
  owner: 'SRE Platform',
  environments: {
    dev: [],
    stage: [
      {
        name: 'mt-qa',
        sources: {
          helmSections,
          kubernetesSecret: {
            name: 'job-executor-secret',
            exampleOnly: true,
            values: {
              OPENAI_API_KEY: '<masked:OPENAI_API_KEY>',
              REDIS_PASSWORD: '<masked:REDIS_PASSWORD>'
            }
          },
          nfsFile: {
            name: 'appsettings.yaml',
            exampleOnly: true,
            content: [
              'storage:',
              '  rootPath: /mnt/wati/jobs',
              'retry:',
              '  maxAttempts: 4',
              'externalApiKey: <masked:externalApiKey>'
            ].join('\\n')
          }
        }
      }
    ],
    prod: []
  }
};

writeJson('service-cloud-api-waba-webhook.json', cloudRunService);
writeJson('service-whatsapp_inbox.json', gkeService);
writeJson('services.json', {
  items: [
    { name: cloudRunService.name, deploymentType: cloudRunService.deploymentType, owner: cloudRunService.owner },
    { name: gkeService.name, deploymentType: gkeService.deploymentType, owner: gkeService.owner }
  ]
});
writeJson('overview.json', {
  health: { pendingRequests: 6, openDrift: 2, failedActions: 1, recentAccessEvents: 4 },
  assets: { managedServices: 2, totalEnvironments: 2, configSources: 5, secretManagedItems: 11 }
});
```

- [ ] **Step 4: Generate fixtures and run tests**

Run:

```bash
npm install
npm run generate:ui-fixtures
npm test
```

Expected:
- `generate:ui-fixtures` writes JSON under `docs/prototypes/config-center-ui/data/`
- `npm test` PASS

- [ ] **Step 5: Commit**

```bash
git add scripts/generate-config-center-ui-fixtures.mjs tests/scripts/generate-config-center-ui-fixtures.test.mjs docs/prototypes/config-center-ui/data/overview.json docs/prototypes/config-center-ui/data/services.json docs/prototypes/config-center-ui/data/service-cloud-api-waba-webhook.json docs/prototypes/config-center-ui/data/service-whatsapp_inbox.json package.json package-lock.json
git commit -m "feat: generate config center ui fixtures"
```

### Task 3: Implement high-fidelity Overview, Workspace, and Service Detail

**Files:**
- Modify: `docs/prototypes/config-center-ui/index.html`
- Modify: `docs/prototypes/config-center-ui/styles.css`
- Modify: `docs/prototypes/config-center-ui/app.js`
- Test: `tests/scripts/generate-config-center-ui-fixtures.test.mjs`

- [ ] **Step 1: Write a failing render test for overview navigation state**

```js
// tests/scripts/render-contract.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';

test('prototype shell defines overview and workspace view roots', () => {
  const html = fs.readFileSync('docs/prototypes/config-center-ui/index.html', 'utf8');
  const js = fs.readFileSync('docs/prototypes/config-center-ui/app.js', 'utf8');

  assert.match(html, /id="app"/);
  assert.match(js, /renderOverview/);
  assert.match(js, /renderWorkspace/);
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `node --test tests/scripts/render-contract.test.mjs`
Expected: FAIL because `renderOverview` and `renderWorkspace` are not implemented

- [ ] **Step 3: Implement Overview and Workspace shell**

```js
// docs/prototypes/config-center-ui/app.js
async function loadJson(name) {
  const response = await fetch(`./data/${name}`);
  return response.json();
}

function renderSidebar(active) {
  return `
    <nav class="sidebar">
      ${['Overview', 'Workspace', 'Requests', 'Drift', 'Access'].map((item) => `
        <button class="nav-item ${item === active ? 'active' : ''}" data-view="${item.toLowerCase()}">${item}</button>
      `).join('')}
    </nav>
  `;
}

function renderOverview(data) {
  return `
    <section class="page overview">
      <header class="page-header">
        <div>
          <h1>Overview</h1>
          <p>Global control-plane snapshot for Config Center.</p>
        </div>
        <span class="refresh-meta">Updated just now</span>
      </header>
      <section class="metric-grid">
        <article class="metric-card"><span>Pending Requests</span><strong>${data.health.pendingRequests}</strong><em>Approval queue</em></article>
        <article class="metric-card"><span>Open Drift</span><strong>${data.health.openDrift}</strong><em>Scopes requiring review</em></article>
        <article class="metric-card"><span>Failed Actions</span><strong>${data.health.failedActions}</strong><em>Recent failed writes</em></article>
        <article class="metric-card"><span>Recent Access Events</span><strong>${data.health.recentAccessEvents}</strong><em>Secret visibility activity</em></article>
      </section>
      <section class="metric-grid assets">
        <article class="metric-card"><span>Managed Services</span><strong>${data.assets.managedServices}</strong></article>
        <article class="metric-card"><span>Total Environments</span><strong>${data.assets.totalEnvironments}</strong></article>
        <article class="metric-card"><span>Config Sources</span><strong>${data.assets.configSources}</strong></article>
        <article class="metric-card"><span>Secret-Managed Items</span><strong>${data.assets.secretManagedItems}</strong></article>
      </section>
      <section class="summary-row">
        <article class="summary-panel"><h2>Operational Summary</h2><ul><li>1 failed action requires retry</li><li>2 drift items remain open</li><li>Secret access volume is normal</li></ul></article>
        <article class="summary-panel"><h2>Coverage Summary</h2><ul><li>Cloud Run and GKE both covered</li><li>Helm values and Secret Manager represented</li><li>Example fixtures fill missing NFS/K8s repo data</li></ul></article>
      </section>
    </section>
  `;
}

function renderWorkspace(services) {
  return `
    <section class="page workspace">
      <header class="page-header">
        <div>
          <h1>Workspace</h1>
          <p>Browse managed configuration by service.</p>
        </div>
      </header>
      <section class="service-list">
        ${services.items.map((item) => `
          <article class="service-card" data-service="${item.name}">
            <strong>${item.name}</strong>
            <span>${item.deploymentType}</span>
            <em>${item.owner}</em>
          </article>
        `).join('')}
      </section>
    </section>
  `;
}
```

- [ ] **Step 4: Add matching high-fidelity styles and rerun tests**

Run:

```bash
node --test tests/scripts/render-contract.test.mjs
npm test
```

Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add docs/prototypes/config-center-ui/index.html docs/prototypes/config-center-ui/styles.css docs/prototypes/config-center-ui/app.js tests/scripts/render-contract.test.mjs
git commit -m "feat: build config center overview and workspace"
```

### Task 4: Implement Service Detail, Env Board, and Env Workspace source views

**Files:**
- Modify: `docs/prototypes/config-center-ui/app.js`
- Modify: `docs/prototypes/config-center-ui/styles.css`
- Modify: `docs/prototypes/config-center-ui/README.md`

- [ ] **Step 1: Write a failing test for environment grouping and source detail labels**

```js
// tests/scripts/service-contract.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';

test('app script contains env grouping and source labels', () => {
  const js = fs.readFileSync('docs/prototypes/config-center-ui/app.js', 'utf8');

  assert.match(js, /Dev/);
  assert.match(js, /Stage/);
  assert.match(js, /Prod/);
  assert.match(js, /Manage Secret Variables/);
  assert.match(js, /Manage Config File/);
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `node --test tests/scripts/service-contract.test.mjs`
Expected: FAIL because the service detail and env workspace rendering does not exist yet

- [ ] **Step 3: Implement service detail and source-specific view rendering**

```js
// docs/prototypes/config-center-ui/app.js
function renderEnvGroups(service) {
  return ['dev', 'stage', 'prod'].map((group) => `
    <section class="env-group">
      <header>${group.toUpperCase()}</header>
      ${(service.environments[group] ?? []).map((env) => `
        <button class="env-row" data-service="${service.name}" data-env="${env.name}">
          <span>${env.name}</span>
          <em>${Object.keys(env.sources).length} source types</em>
        </button>
      `).join('') || '<div class="empty-group">No environments</div>'}
    </section>
  `).join('');
}

function renderSourceDetail(type, source) {
  if (type === 'envVariables') {
    return `<div class="source-detail"><h3>Cloud Run env variables</h3><div class="action-row"><button>View Current</button><button>View History</button><button class="primary">Manage Env Variables</button></div></div>`;
  }
  if (type === 'secretVariables') {
    return `<div class="source-detail"><h3>Cloud Run secret variables</h3><div class="action-row"><button>View Current</button><button>View History</button><button class="primary">Manage Secret Variables</button></div></div>`;
  }
  if (type === 'helmSections') {
    return `<div class="source-detail"><h3>Helm config section</h3><div class="action-row"><button>View Current</button><button>View History</button><button class="primary">Manage Config Section</button></div></div>`;
  }
  if (type === 'kubernetesSecret') {
    return `<div class="source-detail"><h3>Kubernetes Secret</h3><div class="action-row"><button>View Current</button><button>View History</button><button class="primary">Manage Secret Values</button></div></div>`;
  }
  return `<div class="source-detail"><h3>NFS config file</h3><div class="action-row"><button>View Current</button><button>View History</button><button class="primary">Manage Config File</button></div></div>`;
}
```

- [ ] **Step 4: Update README with actual local source repo prerequisites and rerun tests**

```md
<!-- docs/prototypes/config-center-ui/README.md -->
## Local data sources

The fixture generator reads:

- `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-terragrunt-services`
- `/Users/gx.yao/Desktop/WATI/Github/SRE/helmcharts`

Cloud Run and Helm data are extracted from these repositories. Kubernetes Secret and NFS examples remain labeled example fixtures until a source repository is available.
```

Run:

```bash
node --test tests/scripts/service-contract.test.mjs
npm test
```

Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add docs/prototypes/config-center-ui/app.js docs/prototypes/config-center-ui/styles.css docs/prototypes/config-center-ui/README.md tests/scripts/service-contract.test.mjs
git commit -m "feat: add service and env workspace views"
```

### Task 5: Implement source-level Edit and Diff Preview states

**Files:**
- Modify: `docs/prototypes/config-center-ui/app.js`
- Modify: `docs/prototypes/config-center-ui/styles.css`

- [ ] **Step 1: Write a failing test for edit and diff preview state renderers**

```js
// tests/scripts/source-flow-contract.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';

test('app script contains source edit and diff preview renderers', () => {
  const js = fs.readFileSync('docs/prototypes/config-center-ui/app.js', 'utf8');

  assert.match(js, /renderSourceEdit/);
  assert.match(js, /renderDiffPreview/);
  assert.match(js, /Submit for Approval/);
  assert.match(js, /Direct Apply/);
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `node --test tests/scripts/source-flow-contract.test.mjs`
Expected: FAIL because edit and preview state renderers do not exist yet

- [ ] **Step 3: Implement in-place edit and diff preview states**

```js
// docs/prototypes/config-center-ui/app.js
function renderSourceEdit(type, source) {
  return `
    <section class="source-state edit">
      <header class="source-state-head"><h3>Edit</h3><div class="action-row"><button>Cancel</button><button class="primary">Review Changes</button></div></header>
      <div class="editor-surface">${JSON.stringify(source, null, 2)}</div>
    </section>
  `;
}

function renderDiffPreview(summary) {
  return `
    <section class="source-state preview">
      <header class="source-state-head"><h3>Diff Preview</h3></header>
      <pre class="diff-block">${summary}</pre>
      <div class="action-row">
        <button>Back to Edit</button>
        <button>Submit for Approval</button>
        <button class="primary">Direct Apply</button>
      </div>
    </section>
  `;
}
```

- [ ] **Step 4: Run all verification commands**

Run:

```bash
npm run generate:ui-fixtures
npm test
```

Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add docs/prototypes/config-center-ui/app.js docs/prototypes/config-center-ui/styles.css tests/scripts/source-flow-contract.test.mjs
git commit -m "feat: add source edit and diff preview states"
```

### Task 6: Verify prototype usability and document how to open it

**Files:**
- Modify: `docs/prototypes/config-center-ui/README.md`
- Modify: `docs/ui-design.md`

- [ ] **Step 1: Add a failing doc contract test for the prototype entry reference**

```js
// tests/scripts/docs-contract.test.mjs
import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';

test('ui design doc references the high-fidelity prototype location', () => {
  const uiDoc = fs.readFileSync('docs/ui-design.md', 'utf8');
  assert.match(uiDoc, /docs\\/prototypes\\/config-center-ui/);
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `node --test tests/scripts/docs-contract.test.mjs`
Expected: FAIL because `docs/ui-design.md` does not reference the prototype folder yet

- [ ] **Step 3: Update docs with prototype location and launch instructions**

```md
<!-- docs/prototypes/config-center-ui/README.md -->
## Run

1. `npm install`
2. `npm run generate:ui-fixtures`
3. Open `docs/prototypes/config-center-ui/index.html` in a local static server
```

```md
<!-- docs/ui-design.md -->
High-fidelity prototype implementation lives under `docs/prototypes/config-center-ui/` and uses generated fixture data extracted from local source repositories.
```

- [ ] **Step 4: Run final verification**

Run:

```bash
npm test
git status --short
```

Expected:
- `npm test` PASS
- only intended prototype and docs files changed

- [ ] **Step 5: Commit**

```bash
git add docs/prototypes/config-center-ui/README.md docs/ui-design.md tests/scripts/docs-contract.test.mjs
git commit -m "docs: link config center high-fidelity prototype"
```
