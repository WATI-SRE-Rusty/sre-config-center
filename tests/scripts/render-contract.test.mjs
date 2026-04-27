import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';

test('prototype shell defines entry navigation and service-detail handoff markers', () => {
  const html = fs.readFileSync('docs/prototypes/config-center-ui/index.html', 'utf8');
  const js = fs.readFileSync('docs/prototypes/config-center-ui/app.js', 'utf8');

  assert.match(html, /id="app"/);
  assert.match(js, /renderOverview/);
  assert.match(js, /renderWorkspace/);
  assert.match(js, /Overview/);
  assert.match(js, /Workspace/);
  assert.match(js, /Requests/);
  assert.match(js, /Drift/);
  assert.match(js, /Access/);
  assert.match(js, /Service detail/);
  assert.match(js, /Env Workspace/);
  assert.match(js, /Workspace -> service -> env -> source/);
  assert.match(js, /label: 'Workspace'/);
  assert.doesNotMatch(js, /label: 'Scopes'/);
  assert.match(js, /return '#\/workspace'/);
  assert.match(js, /return `#\/workspace\//);
  assert.doesNotMatch(js, /#\/scopes/);
});

test('prototype app keeps service detail lazy and stores only a selected service identifier', () => {
  const js = fs.readFileSync('docs/prototypes/config-center-ui/app.js', 'utf8');

  assert.match(js, /selectedServiceName/);
  assert.doesNotMatch(js, /selectedService:\s*null/);
  assert.doesNotMatch(js, /Promise\.all\(state\.services\.items\.map\(.*ensureServiceDetail/s);
});
