import test from 'node:test';
import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';

const waitForServerUrl = (child) =>
  new Promise((resolve, reject) => {
    let stdout = '';

    const cleanup = () => {
      child.stdout.off('data', onData);
      child.off('error', onError);
      child.off('exit', onExit);
    };

    const onExit = (code) => {
      cleanup();
      reject(new Error(`server exited before startup with code ${code}; output: ${stdout}`));
    };

    const onError = (error) => {
      cleanup();
      reject(error);
    };

    const onData = (chunk) => {
      stdout += chunk.toString('utf8');
      const match = stdout.match(/Serving .* at (http:\/\/127\.0\.0\.1:(\d+)\/)/);
      if (match) {
        cleanup();
        resolve(match[1]);
      }
    };

    child.stdout.on('data', onData);
    child.on('error', onError);
    child.on('exit', onExit);
  });

const requestPath = async (baseUrl, pathname) => {
  const response = await fetch(new URL(pathname, baseUrl));
  return {
    status: response.status,
    body: await response.text()
  };
};

test('prototype server serves the config center UI root page', async () => {
  const child = spawn(process.execPath, ['scripts/serve-config-center-ui-prototype.mjs', '--port', '0'], {
    cwd: process.cwd(),
    stdio: ['ignore', 'pipe', 'pipe']
  });

  try {
    const url = await waitForServerUrl(child);
    const response = await fetch(url);
    const html = await response.text();

    assert.equal(response.status, 200);
    assert.match(html, /<div id="app"><\/div>/);
    assert.match(html, /Config Center Prototype/);

    const malformed = await requestPath(url, '/%E0%A4%A');
    assert.equal(malformed.status, 400);
    assert.match(malformed.body, /Bad Request/);

    const traversal = await requestPath(url, '/..%2f..%2fpackage.json');
    assert.equal(traversal.status, 400);

    const rootAgain = await requestPath(url, '/');
    assert.equal(rootAgain.status, 200);
    assert.match(rootAgain.body, /Config Center Prototype/);
  } finally {
    child.kill('SIGTERM');
    await new Promise((resolve) => child.once('exit', resolve));
  }
});
