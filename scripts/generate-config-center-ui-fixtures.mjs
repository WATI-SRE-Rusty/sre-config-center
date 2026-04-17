import fs from 'node:fs';
import path from 'node:path';
import YAML from 'yaml';

const ROOT = process.cwd();
const OUTPUT = path.join(ROOT, 'docs/prototypes/config-center-ui/data');
const WORKSPACE_ROOT = path.resolve(ROOT, '..');
const DEFAULT_TERRAGRUNT = path.join(WORKSPACE_ROOT, 'wati-terragrunt-services');
const DEFAULT_HELM = path.join(WORKSPACE_ROOT, 'helmcharts');

const CLOUD_RUN_SERVICES = [
  { dir: 'cloud-api-waba-webhook', owner: 'Core Platform' },
  { dir: 'cloud-api-waba-cloud-setup', owner: 'Core Platform' },
  { dir: 'instagram-webhook-service', owner: 'Channel Platform' },
  { dir: 'facebook-messenger-service', owner: 'Channel Platform' },
  { dir: 'campaign-service', owner: 'Marketing Platform' },
  { dir: 'manage-subscription', owner: 'Billing Platform' },
  { dir: 'hubspot-backend', owner: 'Integration Platform' },
  { dir: 'astra-llm-service', owner: 'AI Platform' },
  { dir: 'dead-letter-recovery', owner: 'SRE Platform' },
  { dir: 'media-converter', owner: 'Core Platform' }
];

function readJson(file) {
  return JSON.parse(fs.readFileSync(file, 'utf8'));
}

function readYaml(file) {
  return YAML.parse(fs.readFileSync(file, 'utf8'));
}

/** Replace values GitHub push protection flags so committed fixtures stay safe to publish. */
function scrubFixtureSecrets(value) {
  if (Array.isArray(value)) {
    return value.map((item) => scrubFixtureSecrets(item));
  }
  if (value && typeof value === 'object') {
    const out = {};
    for (const [key, inner] of Object.entries(value)) {
      if (key.includes('Mailgun-Key') && typeof inner === 'string') {
        out[key] = '<example-mailgun-api-key>';
      } else if (typeof inner === 'string' && inner.startsWith('https://hooks.slack.com/services/')) {
        out[key] = 'https://hooks.slack.com/services/T000/B000/example-incoming-webhook';
      } else {
        out[key] = scrubFixtureSecrets(inner);
      }
    }
    return out;
  }
  return value;
}

function writeJson(name, value) {
  fs.mkdirSync(OUTPUT, { recursive: true });
  const safe = scrubFixtureSecrets(value);
  fs.writeFileSync(path.join(OUTPUT, name), JSON.stringify(safe, null, 2) + '\n');
}

function resolveOption(value, fallback) {
  return value?.trim() ? path.resolve(value) : fallback;
}

function assertDirectoryExists(dir, label) {
  if (!fs.existsSync(dir)) {
    throw new Error(`Missing ${label} directory: ${dir}`);
  }

  if (!fs.statSync(dir).isDirectory()) {
    throw new Error(`Expected ${label} to be a directory: ${dir}`);
  }
}

function parseArgs(argv) {
  const args = {};

  for (let index = 0; index < argv.length; index += 1) {
    const value = argv[index];

    if (value === '--terragrunt-root') {
      args.terragruntRoot = argv[++index];
    } else if (value === '--helm-root') {
      args.helmRoot = argv[++index];
    } else if (value.startsWith('--terragrunt-root=')) {
      args.terragruntRoot = value.slice('--terragrunt-root='.length);
    } else if (value.startsWith('--helm-root=')) {
      args.helmRoot = value.slice('--helm-root='.length);
    } else if (value === '--help' || value === '-h') {
      args.help = true;
    }
  }

  return args;
}

function toEnvValues(items = []) {
  return Object.fromEntries(items.map((item) => [item.name, item.value]));
}

function toSecretItems(secretMap = {}) {
  return Object.values(secretMap).map((item) => ({
    name: item.name,
    secret: item.value_source?.secret_key_ref?.secret,
    version: item.value_source?.secret_key_ref?.version,
    currentValue: `<masked:${item.name}>`
  }));
}

const HELM_NAME_MAP = { 'short-running-job-executor': 'whatsapp_inbox' };

function toHelmSections(items = []) {
  return items.map((item) => {
    const displayName = HELM_NAME_MAP[item.name] ?? item.name;
    return { name: `configmap[${displayName}].data`, data: item.data ?? {} };
  });
}

function classifyEnvStage(filename) {
  const name = filename.replace(/\.json$/, '');
  if (/prod/i.test(name)) return 'prod';
  if (/stage|qa/i.test(name)) return 'stage';
  return 'dev';
}

function discoverCloudRunService(configDir, serviceDef) {
  const serviceDir = path.join(configDir, serviceDef.dir);
  if (!fs.existsSync(serviceDir) || !fs.statSync(serviceDir).isDirectory()) {
    return null;
  }

  const jsonFiles = fs.readdirSync(serviceDir).filter((f) => f.endsWith('.json')).sort();
  if (jsonFiles.length === 0) return null;

  const environments = { dev: [], stage: [], prod: [] };

  for (const file of jsonFiles) {
    const envName = file.replace(/\.json$/, '');
    const stage = classifyEnvStage(file);

    try {
      const data = readJson(path.join(serviceDir, file));
      const sources = {};

      const envs = data.envs;
      if (Array.isArray(envs) && envs.length > 0) {
        sources.envVariables = { values: toEnvValues(envs) };
      }

      const secrets = data.envs_secret;
      if (secrets && typeof secrets === 'object' && Object.keys(secrets).length > 0) {
        sources.secretVariables = { items: toSecretItems(secrets) };
      }

      if (Object.keys(sources).length > 0) {
        environments[stage].push({ name: envName, sources });
      }
    } catch {
      // skip malformed files
    }
  }

  const hasAnyEnv = environments.dev.length + environments.stage.length + environments.prod.length > 0;
  if (!hasAnyEnv) return null;

  return {
    name: serviceDef.dir,
    deploymentType: 'Cloud Run',
    owner: serviceDef.owner,
    environments
  };
}

function discoverGkeService(helmValuesDir) {
  const yamlFiles = fs.readdirSync(helmValuesDir)
    .filter((f) => f.endsWith('.yaml') && fs.statSync(path.join(helmValuesDir, f)).isFile())
    .sort();

  const environments = { dev: [], stage: [], prod: [] };

  for (const file of yamlFiles) {
    const envName = file.replace(/\.yaml$/, '');
    const stage = classifyEnvStage(file);

    try {
      const data = readYaml(path.join(helmValuesDir, file));
      const configmaps = data.configmap;
      if (!Array.isArray(configmaps) || configmaps.length === 0) continue;

      const sources = {
        helmSections: toHelmSections(configmaps)
      };

      if (envName === 'mt-qa') {
        sources.kubernetesSecret = {
          name: 'job-executor-secret',
          exampleOnly: true,
          values: {
            OPENAI_API_KEY: '<masked:OPENAI_API_KEY>',
            REDIS_PASSWORD: '<masked:REDIS_PASSWORD>'
          }
        };
        sources.nfsFile = {
          name: 'appsettings.yaml',
          exampleOnly: true,
          content: [
            'storage:',
            '  rootPath: /mnt/wati/jobs',
            'retry:',
            '  maxAttempts: 4',
            'externalApiKey: <masked:externalApiKey>'
          ].join('\n')
        };
      }

      environments[stage].push({ name: envName, sources });
    } catch {
      // skip malformed files
    }
  }

  return {
    name: 'whatsapp_inbox',
    deploymentType: 'GKE',
    owner: 'SRE Platform',
    environments
  };
}

export function generateConfigCenterUiFixtures({
  terragruntRoot = resolveOption(process.env.CONFIG_CENTER_TERRAGRUNT_ROOT, DEFAULT_TERRAGRUNT),
  helmRoot = resolveOption(process.env.CONFIG_CENTER_HELM_ROOT, DEFAULT_HELM)
} = {}) {
  assertDirectoryExists(terragruntRoot, 'terragrunt');
  assertDirectoryExists(helmRoot, 'helm');

  const cloudRunFile = path.join(terragruntRoot, 'config/cloud-api-waba-webhook/mt-dev.json');
  const helmFile = path.join(helmRoot, 'values/wati-mt-latest/mt-qa.yaml');

  if (!fs.existsSync(cloudRunFile)) {
    throw new Error(`Missing terragrunt fixture file: ${cloudRunFile}`);
  }

  if (!fs.existsSync(helmFile)) {
    throw new Error(`Missing helm fixture file: ${helmFile}`);
  }

  const configDir = path.join(terragruntRoot, 'config');
  const helmValuesDir = path.join(helmRoot, 'values/wati-mt-latest');

  const cloudRunServices = CLOUD_RUN_SERVICES
    .map((def) => discoverCloudRunService(configDir, def))
    .filter(Boolean);

  const gkeService = discoverGkeService(helmValuesDir);

  const services = [...cloudRunServices, gkeService];

  const envEntries = services.flatMap((svc) =>
    Object.values(svc.environments).flat()
  );

  const configSourceCount = envEntries.reduce((total, env) => {
    const sources = env.sources ?? {};
    return total + Object.keys(sources).length;
  }, 0);

  let secretManagedItems = 0;
  for (const svc of services) {
    for (const envList of Object.values(svc.environments)) {
      for (const env of envList) {
        const s = env.sources ?? {};
        if (s.secretVariables) secretManagedItems += s.secretVariables.items.length;
        if (s.kubernetesSecret) secretManagedItems += Object.keys(s.kubernetesSecret.values).length;
      }
    }
  }

  for (const svc of services) {
    writeJson(`service-${svc.name}.json`, svc);
  }

  writeJson('services.json', {
    items: services.map((service) => ({
      name: service.name,
      deploymentType: service.deploymentType,
      owner: service.owner
    }))
  });

  writeJson('overview.json', {
    health: {
      pendingRequests: 6,
      openDrift: 2,
      failedActions: 1,
      recentAccessEvents: 4
    },
    assets: {
      managedServices: services.length,
      totalEnvironments: envEntries.length,
      configSources: configSourceCount,
      secretManagedItems
    }
  });
}

function printHelp() {
  process.stdout.write(
    [
      'Usage: node scripts/generate-config-center-ui-fixtures.mjs [options]',
      '',
      'Options:',
      '  --terragrunt-root <path>  Source root for wati-terragrunt-services',
      '  --helm-root <path>        Source root for helmcharts'
    ].join('\n') + '\n'
  );
}

if (import.meta.url === `file://${process.argv[1]}`) {
  const args = parseArgs(process.argv.slice(2));

  if (args.help) {
    printHelp();
  } else {
    generateConfigCenterUiFixtures(args);
  }
}
