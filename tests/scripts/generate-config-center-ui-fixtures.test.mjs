import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import { generateConfigCenterUiFixtures } from '../../scripts/generate-config-center-ui-fixtures.mjs';

await generateConfigCenterUiFixtures();

test('generated fixtures expose overview and workspace entry points', () => {
  const overview = JSON.parse(fs.readFileSync('docs/prototypes/config-center-ui/data/overview.json', 'utf8'));
  const services = JSON.parse(fs.readFileSync('docs/prototypes/config-center-ui/data/services.json', 'utf8'));

  assert.equal(typeof overview.health.pendingRequests, 'number');
  assert.ok(Array.isArray(services.items));
  assert.ok(services.items.some((item) => item.name === 'cloud-api-waba-webhook'));
});

test('generated cloud run fixture uses real mt-dev config values', () => {
  const service = JSON.parse(fs.readFileSync('docs/prototypes/config-center-ui/data/service-cloud-api-waba-webhook.json', 'utf8'));
  const env = service.environments.dev.find((item) => item.name === 'mt-dev');
  const secret = env.sources.secretVariables.items.find((item) => item.name === 'CLARE_SECRET_KEY');

  assert.equal(env.sources.envVariables.values.DD_ENV, 'mt-dev');
  assert.equal(secret.secret, 'dev_CLARE_SECRET_KEY');
});

test('generated gke fixture includes helm section names from mt-qa', () => {
  const service = JSON.parse(fs.readFileSync('docs/prototypes/config-center-ui/data/service-whatsapp_inbox.json', 'utf8'));
  const env = service.environments.stage.find((item) => item.name === 'mt-qa');

  assert.ok(env.sources.helmSections.some((item) => item.name === 'configmap[whatsapp_inbox].data'));
  assert.ok(env.sources.helmSections.some((item) => item.name === 'configmap[common].data'));
  assert.equal(
    env.sources.helmSections.find((item) => item.name === 'configmap[common].data').data.AppSettings__DbName,
    'mt-qa-Tenants'
  );
  assert.equal(
    env.sources.helmSections.find((item) => item.name === 'configmap[whatsapp_inbox].data').data.BackendFeature__HandleCommon,
    'true'
  );
});
