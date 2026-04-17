# Config Center UI Prototype

> **This is a design prototype, not production code.**
> The production frontend lives (or will live) in `frontend/`. Do not build features on top of this prototype.
> Use this only as a visual reference alongside `docs/ui-design.md`.

Static high-fidelity prototype for the entry redesign. Data is generated into `data/` from local source repositories before opening the page.

Use `npm run generate:ui-fixtures` to refresh the JSON fixtures. The generator accepts `CONFIG_CENTER_TERRAGRUNT_ROOT` and `CONFIG_CENTER_HELM_ROOT`, or the equivalent `--terragrunt-root` and `--helm-root` CLI options, when the sibling repos live somewhere other than the default workspace layout.

To open the prototype locally from this repo:

1. Install dependencies from a clean checkout:

   ```bash
   npm install
   ```

2. Generate the fixtures:

   ```bash
   npm run generate:ui-fixtures
   ```

3. Start the local static server:

   ```bash
   npm run serve:config-center-ui
   ```

4. Open the prototype at:

   ```text
   http://127.0.0.1:4173/
   ```

   Pass `--port <port>` or `--host <host>` to `npm run serve:config-center-ui -- ...` if you need a different address.

## Documentation screenshots

PNG captures for embedding in `docs/ui-design.md` (or other docs):

1. Install Playwright browsers once (after `npm install`):

   ```bash
   npx playwright install chromium
   ```

2. Either start the server in one terminal and capture in another:

   ```bash
   npm run serve:config-center-ui
   npm run screenshot:config-center-ui
   ```

   Or run the static server automatically (exits when done):

   ```bash
   npm run screenshot:config-center-ui -- --serve
   ```

3. Optional: capture **Edit** mode on the GKE workspace (clicks the primary “Manage …” action):

   ```bash
   npm run screenshot:config-center-ui -- --serve --interactions
   ```

Output directory: `docs/screenshots/config-center-ui/`. Override with `--out <dir>` or point at a running server with `--base http://127.0.0.1:PORT`.

## Local data sources

The fixture generator reads:

- `/Users/gx.yao/Desktop/WATI/Github/SRE/wati-terragrunt-services`
- `/Users/gx.yao/Desktop/WATI/Github/SRE/helmcharts`

If those sibling repos live elsewhere, set `CONFIG_CENTER_TERRAGRUNT_ROOT` and `CONFIG_CENTER_HELM_ROOT` before running the fixture generator, or pass `--terragrunt-root` and `--helm-root` directly to the generator script.

Cloud Run and Helm data are extracted from these repositories. Kubernetes Secret and NFS examples remain labeled example fixtures until a source repository is available.

The selected source detail now supports a static same-page `View -> Edit -> Diff Preview` flow for Cloud Run env variables, Cloud Run secret variables, Helm config sections, Kubernetes Secret values, and NFS config files.
