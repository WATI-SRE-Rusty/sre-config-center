import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';

test('app script keeps Task 4 selector-driven env workspace contract', () => {
  const js = fs.readFileSync('docs/prototypes/config-center-ui/app.js', 'utf8');

  assert.match(js, /selectedEnvName/);
  assert.match(js, /selectedSourceType/);
  assert.match(js, /renderEnvWorkspace/);
  assert.match(js, /renderSourceDetail\(selectedSourceType,\s*selectedSource\)/);
  assert.match(js, /data-env="\$\{env\.name\}"/);
  assert.match(js, /data-source="\$\{type\}"/);
  assert.match(js, /Manage Env Variables/);
  assert.match(js, /Manage Secret Variables/);
  assert.match(js, /Manage Config Section/);
  assert.match(js, /Manage Secret Values/);
  assert.match(js, /Manage Config File/);
  assert.match(js, /Populated env groups/);
  assert.doesNotMatch(js, /<span>Env groups<\/span><strong>\$\{groups\.length\}<\/strong>/);
});
