import { chromium } from 'playwright';
import { spawn } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';
import process from 'node:process';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const REPO_ROOT = path.resolve(__dirname, '..');

function printHelp() {
  process.stdout.write(
    [
      'Capture PNG screenshots of the Config Center UI prototype for documentation.',
      '',
      'Usage: node scripts/screenshot-config-center-ui-prototype.mjs [options]',
      '',
      'Options:',
      '  --base <url>     Prototype root URL (default: CONFIG_CENTER_UI_BASE_URL or http://127.0.0.1:4173)',
      '  --out <dir>      Output directory (default: docs/screenshots/config-center-ui)',
      '  --width <n>      Viewport width (default: 1440)',
      '  --height <n>     Viewport height (default: 900)',
      '  --full-page      Capture full scrollable page instead of viewport',
      '  --headed         Run browser with UI (debug)',
      '  --interactions   Extra shots: workspace edit mode (clicks Manage on first source)',
      '  --serve          Start static server on --port (killed when script exits)',
      '  --port <n>       Port for --serve (default: 4173)',
      '  -h, --help       Show this help',
      '',
      'Prerequisites:',
      '  npm install',
      '  npx playwright install chromium',
      '',
      'Typical workflow:',
      '  npm run serve:config-center-ui   # terminal 1',
      '  npm run screenshot:config-center-ui   # terminal 2',
      '',
      'Or one-shot:',
      '  npm run screenshot:config-center-ui -- --serve',
      ''
    ].join('\n')
  );
}

function parseArgs(argv) {
  const args = {
    base: process.env.CONFIG_CENTER_UI_BASE_URL || 'http://127.0.0.1:4173',
    out: path.join(REPO_ROOT, 'docs/screenshots/config-center-ui'),
    width: 1440,
    height: 900,
    fullPage: false,
    headed: false,
    interactions: false,
    serve: false,
    port: 4173,
    help: false,
    invalid: false
  };

  for (let i = 2; i < argv.length; i += 1) {
    const a = argv[i];
    if (a === '--help' || a === '-h') {
      args.help = true;
    } else if (a === '--full-page') {
      args.fullPage = true;
    } else if (a === '--headed') {
      args.headed = true;
    } else if (a === '--interactions') {
      args.interactions = true;
    } else if (a === '--serve') {
      args.serve = true;
    } else if (a === '--base') {
      args.base = argv[++i];
    } else if (a.startsWith('--base=')) {
      args.base = a.slice('--base='.length);
    } else if (a === '--out') {
      args.out = path.resolve(REPO_ROOT, argv[++i]);
    } else if (a.startsWith('--out=')) {
      args.out = path.resolve(REPO_ROOT, a.slice('--out='.length));
    } else if (a === '--width') {
      args.width = Number(argv[++i]);
    } else if (a.startsWith('--width=')) {
      args.width = Number(a.slice('--width='.length));
    } else if (a === '--height') {
      args.height = Number(argv[++i]);
    } else if (a.startsWith('--height=')) {
      args.height = Number(a.slice('--height='.length));
    } else if (a === '--port') {
      args.port = Number(argv[++i]);
    } else if (a.startsWith('--port=')) {
      args.port = Number(a.slice('--port='.length));
    } else {
      process.stderr.write(`Unknown argument: ${a}\n`);
      args.invalid = true;
    }
  }

  return args;
}

function buildUrl(base, segments) {
  const root = base.replace(/\/$/, '');
  const hash = segments.map((s) => encodeURIComponent(s)).join('/');
  return `${root}/#/${hash}`;
}

const delay = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

async function waitForServer(origin, { retries = 40, delayMs = 250 } = {}) {
  const ping = `${origin.replace(/\/$/, '')}/`;
  for (let i = 0; i < retries; i += 1) {
    try {
      const res = await fetch(ping, { method: 'GET' });
      if (res.ok) {
        return;
      }
    } catch {
      /* retry */
    }
    await new Promise((r) => setTimeout(r, delayMs));
  }
  throw new Error(
    `Prototype server not reachable at ${ping}. Start it with: npm run serve:config-center-ui\n` +
      'Or run this script with --serve (requires a free port).'
  );
}

async function main() {
  const args = parseArgs(process.argv);
  if (args.invalid) {
    printHelp();
    process.exit(1);
  }
  if (args.help) {
    printHelp();
    process.exit(0);
  }

  let serverChild = null;
  let baseUrl = args.base.replace(/\/$/, '');

  if (args.serve) {
    const serveScript = path.join(REPO_ROOT, 'scripts/serve-config-center-ui-prototype.mjs');
    serverChild = spawn(process.execPath, [serveScript, '--host', '127.0.0.1', '--port', String(args.port)], {
      cwd: REPO_ROOT,
      stdio: 'ignore',
      detached: false
    });
    baseUrl = `http://127.0.0.1:${args.port}`;
    const onExit = () => {
      if (serverChild && !serverChild.killed) {
        serverChild.kill('SIGTERM');
      }
    };
    process.on('exit', onExit);
    process.on('SIGINT', () => {
      onExit();
      process.exit(130);
    });
    await new Promise((resolve, reject) => {
      serverChild.once('error', reject);
      setTimeout(resolve, 300);
    });
  }

  await waitForServer(baseUrl);

  fs.mkdirSync(args.out, { recursive: true });

  const shots = [
    { file: 'overview.png', segments: ['overview'] },
    { file: 'scopes-list.png', segments: ['scopes'] },
    { file: 'scopes-whatsapp_inbox.png', segments: ['scopes', 'whatsapp_inbox'] },
    {
      file: 'scopes-whatsapp_inbox-mt-dev-analytics.png',
      segments: ['scopes', 'whatsapp_inbox', 'mt-dev-analytics']
    },
    { file: 'requests-list.png', segments: ['requests'] },
    { file: 'requests-req-042.png', segments: ['requests', 'REQ-042'] },
    { file: 'drift.png', segments: ['drift'] },
    { file: 'access.png', segments: ['access'] },
    { file: 'users.png', segments: ['users'] }
  ];

  const browser = await chromium.launch({ headless: !args.headed });
  const context = await browser.newContext({
    viewport: { width: args.width, height: args.height },
    deviceScaleFactor: 1
  });
  const page = await context.newPage();

  const capture = async (file, segments) => {
    const url = buildUrl(baseUrl, segments);
    await page.goto(url, { waitUntil: 'domcontentloaded' });
    await page.waitForSelector('aside.sidebar', { timeout: 20_000 });
    await delay(200);
    const outPath = path.join(args.out, file);
    await page.screenshot({ path: outPath, fullPage: args.fullPage });
    process.stdout.write(`Wrote ${path.relative(REPO_ROOT, outPath)}\n`);
  };

  for (const { file, segments } of shots) {
    await capture(file, segments);
  }

  if (args.interactions) {
    await page.goto(buildUrl(baseUrl, ['scopes', 'whatsapp_inbox', 'mt-dev-analytics']), {
      waitUntil: 'domcontentloaded'
    });
    await page.waitForSelector('aside.sidebar', { timeout: 20_000 });
    await delay(200);
    const manage = page.locator('button[data-source-action="manage"]').first();
    await manage.waitFor({ state: 'visible', timeout: 15_000 });
    await manage.click();
    await page.waitForSelector('.mode-badge.mode-edit', { timeout: 10_000 });
    await delay(200);
    const editPath = path.join(args.out, 'scopes-workspace-edit-mode.png');
    await page.screenshot({ path: editPath, fullPage: args.fullPage });
    process.stdout.write(`Wrote ${path.relative(REPO_ROOT, editPath)}\n`);
  }

  await browser.close();

  if (serverChild && !serverChild.killed) {
    serverChild.kill('SIGTERM');
  }
}

main().catch((err) => {
  process.stderr.write(`${err.stack || err}\n`);
  process.exit(1);
});
