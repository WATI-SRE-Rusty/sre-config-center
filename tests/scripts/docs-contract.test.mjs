import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';

test('ui design doc references the config center prototype location', () => {
  const doc = fs.readFileSync('docs/ui-design.md', 'utf8');

  assert.match(doc, /docs\/prototypes\/config-center-ui\//);
  assert.match(doc, /4-item top-level navigation model/);
  assert.match(doc, /#\/workspace\/\{serviceName\}/);
});
