const app = document.querySelector('#app');

/* ── SVG Icons (Heroicons outline 24x24, scaled to 16/18px via CSS) ── */

const icons = {
  arrowLeft: '<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" d="M10.5 19.5L3 12m0 0l7.5-7.5M3 12h18" /></svg>',
  grid: '<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" d="M3.75 6A2.25 2.25 0 016 3.75h2.25A2.25 2.25 0 0110.5 6v2.25a2.25 2.25 0 01-2.25 2.25H6a2.25 2.25 0 01-2.25-2.25V6zM3.75 15.75A2.25 2.25 0 016 13.5h2.25a2.25 2.25 0 012.25 2.25V18a2.25 2.25 0 01-2.25 2.25H6A2.25 2.25 0 013.75 18v-2.25zM13.5 6a2.25 2.25 0 012.25-2.25H18A2.25 2.25 0 0120.25 6v2.25A2.25 2.25 0 0118 10.5h-2.25a2.25 2.25 0 01-2.25-2.25V6zM13.5 15.75a2.25 2.25 0 012.25-2.25H18a2.25 2.25 0 012.25 2.25V18A2.25 2.25 0 0118 20.25h-2.25A2.25 2.25 0 0113.5 18v-2.25z" /></svg>',
  folder: '<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" d="M2.25 12.75V12A2.25 2.25 0 014.5 9.75h15A2.25 2.25 0 0121.75 12v.75m-8.69-6.44l-2.12-2.12a1.5 1.5 0 00-1.061-.44H4.5A2.25 2.25 0 002.25 6v12a2.25 2.25 0 002.25 2.25h15A2.25 2.25 0 0021.75 18V9a2.25 2.25 0 00-2.25-2.25h-5.379a1.5 1.5 0 01-1.06-.44z" /></svg>',
  inbox: '<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" d="M2.25 13.5h3.86a2.25 2.25 0 012.012 1.244l.256.512a2.25 2.25 0 002.013 1.244h3.218a2.25 2.25 0 002.013-1.244l.256-.512a2.25 2.25 0 012.013-1.244h3.859m-17.5 0V6.75A2.25 2.25 0 014.5 4.5h15A2.25 2.25 0 0121.75 6.75v6.75m-17.5 0v4.5A2.25 2.25 0 006.75 20.25h10.5A2.25 2.25 0 0019.5 18v-4.5m-17.5 0h17.5" /></svg>',
  bolt: '<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" d="M3.75 13.5l10.5-11.25L12 10.5h8.25L9.75 21.75 12 13.5H3.75z" /></svg>',
  shield: '<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75L11.25 15 15 9.75m-3-7.036A11.959 11.959 0 013.598 6 11.99 11.99 0 003 9.749c0 5.592 3.824 10.29 9 11.623 5.176-1.332 9-6.03 9-11.622 0-1.31-.21-2.571-.598-3.751h-.152c-3.196 0-6.1-1.248-8.25-3.285z" /></svg>',
  clock: '<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" d="M12 6v6h4.5m4.5 0a9 9 0 11-18 0 9 9 0 0118 0z" /></svg>',
  cog: '<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" d="M9.594 3.94c.09-.542.56-.94 1.11-.94h2.593c.55 0 1.02.398 1.11.94l.213 1.281c.063.374.313.686.645.87.074.04.147.083.22.127.324.196.72.257 1.075.124l1.217-.456a1.125 1.125 0 011.37.49l1.296 2.247a1.125 1.125 0 01-.26 1.431l-1.003.827c-.293.24-.438.613-.431.992a6.759 6.759 0 010 .255c-.007.378.138.75.43.99l1.005.828c.424.35.534.954.26 1.43l-1.298 2.247a1.125 1.125 0 01-1.369.491l-1.217-.456c-.355-.133-.75-.072-1.076.124a6.57 6.57 0 01-.22.128c-.331.183-.581.495-.644.869l-.213 1.28c-.09.543-.56.941-1.11.941h-2.594c-.55 0-1.02-.398-1.11-.94l-.213-1.281c-.062-.374-.312-.686-.644-.87a6.52 6.52 0 01-.22-.127c-.325-.196-.72-.257-1.076-.124l-1.217.456a1.125 1.125 0 01-1.369-.49l-1.297-2.247a1.125 1.125 0 01.26-1.431l1.004-.827c.292-.24.437-.613.43-.992a6.932 6.932 0 010-.255c.007-.378-.138-.75-.43-.99l-1.004-.828a1.125 1.125 0 01-.26-1.43l1.297-2.247a1.125 1.125 0 011.37-.491l1.216.456c.356.133.751.072 1.076-.124.072-.044.146-.087.22-.128.332-.183.582-.495.644-.869l.214-1.281z" /><path stroke-linecap="round" stroke-linejoin="round" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" /></svg>',
  user: '<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" d="M15.75 6a3.75 3.75 0 11-7.5 0 3.75 3.75 0 017.5 0zM4.501 20.118a7.5 7.5 0 0114.998 0A17.933 17.933 0 0112 21.75c-2.676 0-5.216-.584-7.499-1.632z" /></svg>',
  refresh: '<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" d="M16.023 9.348h4.992v-.001M2.985 19.644v-4.992m0 0h4.992m-4.993 0l3.181 3.183a8.25 8.25 0 0013.803-3.7M4.031 9.865a8.25 8.25 0 0113.803-3.7l3.181 3.185" /></svg>',
  cube: '<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" d="M21 7.5l-9-5.25L3 7.5m18 0l-9 5.25m9-5.25v9l-9 5.25M3 7.5l9 5.25M3 7.5v9l9 5.25m0-9v9" /></svg>',
  lock: '<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" d="M16.5 10.5V6.75a4.5 4.5 0 10-9 0v3.75m-.75 11.25h10.5a2.25 2.25 0 002.25-2.25v-6.75a2.25 2.25 0 00-2.25-2.25H6.75a2.25 2.25 0 00-2.25 2.25v6.75a2.25 2.25 0 002.25 2.25z" /></svg>',
  users: '<svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor"><path stroke-linecap="round" stroke-linejoin="round" d="M15 19.128a9.38 9.38 0 002.625.372 9.337 9.337 0 004.121-.952 4.125 4.125 0 00-7.533-2.493M15 19.128v-.003c0-1.113-.285-2.16-.786-3.07M15 19.128v.106A12.318 12.318 0 018.624 21c-2.331 0-4.512-.645-6.374-1.766l-.001-.109a6.375 6.375 0 0111.964-3.07M12 6.375a3.375 3.375 0 11-6.75 0 3.375 3.375 0 016.75 0zm8.25 2.25a2.625 2.625 0 11-5.25 0 2.625 2.625 0 015.25 0z" /></svg>'
};

const LOCK_ICON = icons.lock;

const navItems = [
  { key: 'overview',  label: 'Overview', icon: 'grid' },
  { key: 'workspace', label: 'Workspace', icon: 'folder' },
  { key: 'requests',  label: 'Requests', icon: 'inbox',  badge: 6 },
  { key: 'drift',     label: 'Drift',    icon: 'bolt',   badge: 2 },
  { key: 'access',    label: 'Access',   icon: 'shield' }
];

const envStageOrder = ['dev', 'stage', 'prod'];
const envStageLabels = { dev: 'Dev', stage: 'Stage', prod: 'Prod' };

/* ── Mock Data ── */

const MOCK_REQUESTS = [
  {
    id: 'REQ-043', service: 'cloud-api-waba-webhook', env: 'mt-dev-analytics',
    sourceType: 'envVariables', type: 'restore', submitter: 'grace.yu@wati.io',
    submittedAt: '2026-04-16T10:45:00Z', status: 'pending',
    restoreNote: 'Restore to state before REQ-041 — trace sampling change caused unexpected load in dev.',
    restoreHistoryRef: 'HIST-002',
    changes: [
      { kind: 'update', label: 'LOG_LEVEL', from: 'debug', to: 'info' },
      { kind: 'delete', label: 'ENABLE_TRACE_SAMPLING', from: 'true' }
    ]
  },
  {
    id: 'REQ-042', service: 'whatsapp_inbox', env: 'mt-dev-analytics',
    sourceType: 'helmSections', submitter: 'alan.chan@wati.io',
    submittedAt: '2026-04-16T08:14:00Z', status: 'pending',
    sectionName: 'configmap[common].data',
    changes: [
      { kind: 'update', label: 'ConversationQuery__UseAtlasSearch', from: '"true"', to: '"false"' },
      { kind: 'add', label: 'BackendFeature__EnableNewInboxUI', to: '"true"' }
    ]
  },
  {
    id: 'REQ-041', service: 'cloud-api-waba-webhook', env: 'mt-dev-analytics',
    sourceType: 'envVariables', submitter: 'grace.yu@wati.io',
    submittedAt: '2026-04-15T17:52:00Z', status: 'pending',
    changes: [
      { kind: 'update', label: 'LOG_LEVEL', from: 'info', to: 'debug' },
      { kind: 'add', label: 'ENABLE_TRACE_SAMPLING', to: 'true' }
    ]
  },
  {
    id: 'REQ-040', service: 'instagram-webhook-service', env: 'mt-stage',
    sourceType: 'secretVariables', submitter: 'bob.lee@wati.io',
    submittedAt: '2026-04-15T14:30:00Z', status: 'pending',
    changes: [
      { kind: 'update', label: 'FACEBOOK_APP_SECRET', from: '<masked:FACEBOOK_APP_SECRET>', to: '<masked:FACEBOOK_APP_SECRET>' }
    ],
    secretNames: { 'FACEBOOK_APP_SECRET': 'mt-stage-instagram-webhook-service-FACEBOOK_APP_SECRET' }
  },
  {
    id: 'REQ-039', service: 'whatsapp_inbox', env: 'mt-qa',
    sourceType: 'kubernetesSecret', submitter: 'alan.chan@wati.io',
    submittedAt: '2026-04-15T11:00:00Z', status: 'pending',
    changes: [
      { kind: 'add', label: 'AlloyDB__ConnectionString', to: '<masked:ConnectionString>' }
    ]
  },
  {
    id: 'REQ-038', service: 'campaign-service', env: 'mt-dev',
    sourceType: 'envVariables', submitter: 'sarah.kim@wati.io',
    submittedAt: '2026-04-14T16:20:00Z', status: 'pending',
    changes: [
      { kind: 'update', label: 'MAX_BATCH_SIZE', from: '500', to: '1000' },
      { kind: 'update', label: 'WORKER_CONCURRENCY', from: '4', to: '8' }
    ]
  },
  {
    id: 'REQ-037', service: 'hubspot-backend', env: 'mt-dev',
    sourceType: 'envVariables', submitter: 'david.wong@wati.io',
    submittedAt: '2026-04-14T09:05:00Z', status: 'pending',
    changes: [
      { kind: 'delete', label: 'LEGACY_SYNC_ENABLED', from: 'true' },
      { kind: 'add', label: 'HUBSPOT_V3_API_ENABLED', to: 'true' }
    ]
  },
  {
    id: 'REQ-036', service: 'astra-llm-service', env: 'mt-stage',
    sourceType: 'envVariables', submitter: 'grace.yu@wati.io',
    submittedAt: '2026-04-13T15:40:00Z', status: 'approved',
    approvedBy: 'alan.chan@wati.io', approvedAt: '2026-04-13T18:00:00Z',
    changes: [
      { kind: 'update', label: 'MODEL_TIMEOUT_MS', from: '30000', to: '45000' }
    ]
  },
  {
    id: 'REQ-035', service: 'dead-letter-recovery', env: 'mt-prod',
    sourceType: 'envVariables', submitter: 'bob.lee@wati.io',
    submittedAt: '2026-04-12T10:10:00Z', status: 'rejected',
    rejectedBy: 'alan.chan@wati.io', rejectedAt: '2026-04-12T14:00:00Z',
    rejectionReason: 'Prod change requires dual approval. Re-submit with two approvers.',
    changes: [
      { kind: 'update', label: 'RETRY_DELAY_SECONDS', from: '30', to: '5' }
    ]
  }
];

const MOCK_DRIFT = [
  {
    id: 'DFT-018', service: 'whatsapp_inbox', env: 'mt-prod',
    sourceType: 'helmSections', sectionName: 'configmap[common].data',
    driftClass: 'untracked-mutation', severity: 'high',
    detectedAt: '2026-04-16T06:30:00Z',
    description: 'Live value of BackendFeature__HandleWebhook differs from last approved state. Possible manual kubectl edit.',
    driftedKeys: [
      { key: 'BackendFeature__HandleWebhook', expected: '"true"', actual: '"false"' }
    ]
  },
  {
    id: 'DFT-017', service: 'cloud-api-waba-webhook', env: 'mt-stage',
    sourceType: 'envVariables',
    driftClass: 'config-lag', severity: 'medium',
    detectedAt: '2026-04-15T22:10:00Z',
    description: 'Approved change REQ-036 was applied to mt-stage but ENABLE_TRACE_SAMPLING was not propagated.',
    driftedKeys: [
      { key: 'ENABLE_TRACE_SAMPLING', expected: 'true', actual: '(missing)' }
    ]
  }
];

const MOCK_ACCESS = [
  {
    id: 'ACE-091', user: 'alan.chan@wati.io', service: 'whatsapp_inbox', env: 'mt-qa',
    sourceType: 'kubernetesSecret', action: 'reveal',
    accessedAt: '2026-04-16T09:45:00Z', reason: 'Debug AlloyDB connectivity issue',
    keys: ['AlloyDB__ConnectionString', 'Security__JwtAuth__Secret']
  },
  {
    id: 'ACE-090', user: 'grace.yu@wati.io', service: 'cloud-api-waba-webhook', env: 'mt-prod',
    sourceType: 'secretVariables', action: 'reveal',
    accessedAt: '2026-04-15T20:10:00Z', reason: 'Verify webhook secret rotation',
    keys: ['WEBHOOK_SECRET']
  },
  {
    id: 'ACE-089', user: 'bob.lee@wati.io', service: 'instagram-webhook-service', env: 'mt-stage',
    sourceType: 'secretVariables', action: 'rotate',
    accessedAt: '2026-04-15T15:00:00Z', reason: 'Scheduled quarterly rotation',
    keys: ['FACEBOOK_APP_SECRET', 'FACEBOOK_VERIFY_TOKEN']
  },
  {
    id: 'ACE-088', user: 'sarah.kim@wati.io', service: 'whatsapp_inbox', env: 'mt-qa',
    sourceType: 'nfsFile', action: 'reveal',
    accessedAt: '2026-04-14T11:20:00Z', reason: 'Audit appsettings before QA deploy',
    keys: ['appsettings.json']
  }
];

const MOCK_SOURCE_HISTORY = [
  {
    id: 'HIST-004',
    changedBy: 'alan.chan@wati.io',
    changedAt: '2026-04-14T16:20:00Z',
    summary: '2 keys changed',
    requestId: 'REQ-038',
    changes: [
      { kind: 'update', label: 'BackendFeature__HandleWebhook', from: '"false"', to: '"true"' },
      { kind: 'update', label: 'MAX_TIMEOUT', from: '30000', to: '60000' }
    ]
  },
  {
    id: 'HIST-003',
    changedBy: 'grace.yu@wati.io',
    changedAt: '2026-04-12T11:00:00Z',
    summary: '1 key added',
    requestId: 'REQ-035',
    changes: [
      { kind: 'add', label: 'ENABLE_METRICS', to: 'true' }
    ]
  },
  {
    id: 'HIST-002',
    changedBy: 'bob.lee@wati.io',
    changedAt: '2026-04-10T09:30:00Z',
    summary: '1 key changed, 1 key removed',
    requestId: 'REQ-031',
    changes: [
      { kind: 'update', label: 'LOG_LEVEL', from: 'debug', to: 'info' },
      { kind: 'delete', label: 'DEBUG_VERBOSE', from: 'true' }
    ]
  },
  {
    id: 'HIST-001',
    changedBy: 'grace.yu@wati.io',
    changedAt: '2026-04-08T14:00:00Z',
    summary: 'Initial state',
    requestId: null,
    changes: []
  }
];

const MOCK_USERS = [
  { id: 'u-001', name: 'Grace Yu',      email: 'grace.yu@wati.io',      role: 'tl',  team: 'SRE',      status: 'active',   lastActive: '2026-04-16T10:00:00Z' },
  { id: 'u-002', name: 'Alan Chan',     email: 'alan.chan@wati.io',      role: 'sre', team: 'Platform', status: 'active',   lastActive: '2026-04-16T09:45:00Z' },
  { id: 'u-003', name: 'Bob Lee',       email: 'bob.lee@wati.io',        role: 'sre', team: 'Platform', status: 'active',   lastActive: '2026-04-15T15:00:00Z' },
  { id: 'u-004', name: 'Sarah Kim',     email: 'sarah.kim@wati.io',      role: 'qa',  team: 'Quality',  status: 'active',   lastActive: '2026-04-14T11:20:00Z' },
  { id: 'u-005', name: 'Carol Wang',    email: 'carol.wang@wati.io',     role: 'qa',  team: 'Quality',  status: 'active',   lastActive: '2026-04-15T14:22:00Z' },
  { id: 'u-006', name: 'David Kim',     email: 'david.kim@wati.io',      role: 'dev', team: 'Backend',  status: 'active',   lastActive: '2026-04-16T09:15:00Z' },
  { id: 'u-007', name: 'Eva Martinez',  email: 'eva.martinez@wati.io',   role: 'dev', team: 'Backend',  status: 'active',   lastActive: '2026-04-14T16:45:00Z' },
  { id: 'u-008', name: 'Frank Zhang',   email: 'frank.zhang@wati.io',    role: 'dev', team: 'Frontend', status: 'active',   lastActive: '2026-04-13T11:30:00Z' },
  { id: 'u-009', name: 'Henry Liu',     email: 'henry.liu@wati.io',      role: 'dev', team: 'Infra',    status: 'active',   lastActive: '2026-04-15T13:00:00Z' },
  { id: 'u-010', name: 'Iris Park',     email: 'iris.park@wati.io',      role: 'qa',  team: 'Quality',  status: 'inactive', lastActive: '2026-04-10T09:00:00Z' },
  { id: 'u-011', name: 'James Wilson',  email: 'james.wilson@wati.io',   role: 'dev', team: 'Backend',  status: 'inactive', lastActive: '2026-04-08T17:00:00Z' },
  { id: 'u-012', name: 'Kevin Torres',  email: 'kevin.torres@wati.io',   role: 'tl',  team: 'Backend',  status: 'active',   lastActive: '2026-04-16T08:30:00Z' }
];

const ROLE_META = {
  tl:  { label: 'TL',  badgeClass: 'subtle',  desc: 'Tech Lead',                permissions: ['Approve requests', 'Reject requests', 'Manage scopes', 'Manage users', 'Reveal secrets', 'View all'] },
  sre: { label: 'SRE', badgeClass: 'success', desc: 'Site Reliability Engineer', permissions: ['Create requests', 'Manage own scopes', 'Reveal secrets', 'View all'] },
  qa:  { label: 'QA',  badgeClass: 'warn',    desc: 'Quality Assurance',         permissions: ['Create read requests', 'View own team configs', 'Limited reveal'] },
  dev: { label: 'Dev', badgeClass: '',         desc: 'Developer',                 permissions: ['Create change requests', 'View own team configs'] }
};

const sourceTypeMeta = {
  envVariables: { title: 'Cloud Run Env Variables', label: 'Env variables' },
  secretVariables: { title: 'Cloud Run Secret Variables', label: 'Secret variables' },
  helmSections: { title: 'Helm ConfigMaps', label: 'Helm configmaps' }, // Manage Config Section
  kubernetesSecret: { title: 'Kubernetes Secret', label: 'Kubernetes Secret' },
  nfsFile: { title: 'NFS Config File', label: 'NFS config file' }
};

const state = {
  activeView: 'overview',
  overview: null,
  services: null,
  serviceDetails: new Map(),
  serviceDetailErrors: new Map(),
  sourceDrafts: new Map(),
  sourceSubmission: null,
  selectedServiceName: null,
  selectedEnvName: null,
  selectedSourceType: null,
  sourceDetailMode: 'view',
  expandedHistoryId: null,
  selectedRequestId: null
};

/* ── Hash Router ── */

const viewToRoute = { overview: 'overview', workspace: 'workspace', requests: 'requests', drift: 'drift', access: 'access', users: 'users' };
const routeToView = Object.fromEntries(Object.entries(viewToRoute).map(([k, v]) => [v, k]));

const buildHash = () => {
  const view = viewToRoute[state.activeView] ?? 'overview';
  if (state.activeView === 'requests' && state.selectedRequestId) {
    return `#/requests/${encodeURIComponent(state.selectedRequestId)}`;
  }
  if (state.activeView !== 'workspace') return `#/${view}`;
  if (!state.selectedServiceName) return '#/workspace';
  if (!state.selectedEnvName) return `#/workspace/${encodeURIComponent(state.selectedServiceName)}`;
  return `#/workspace/${encodeURIComponent(state.selectedServiceName)}/${encodeURIComponent(state.selectedEnvName)}`;
};

const parseHash = () => {
  const hash = location.hash.replace(/^#\/?/, '');
  const segments = hash.split('/').map(decodeURIComponent).filter(Boolean);
  const route = segments[0] || 'overview';
  const view = routeToView[route] ?? 'overview';

  return {
    activeView: view,
    selectedServiceName: view === 'workspace' ? (segments[1] || null) : null,
    selectedEnvName: view === 'workspace' ? (segments[2] || null) : null,
    selectedRequestId: view === 'requests' ? (segments[1] || null) : null
  };
};

const pushRoute = () => {
  const target = buildHash();
  if (location.hash !== target) {
    history.pushState(null, '', target);
  }
};

const replaceRoute = () => {
  const target = buildHash();
  if (location.hash !== target) {
    history.replaceState(null, '', target);
  }
};

const navigateTo = async (view, serviceName = null, envName = null) => {
  state.activeView = view;
  state.selectedServiceName = serviceName;
  state.selectedEnvName = envName;
  state.sourceDetailMode = 'view';

  if (view === 'workspace' && serviceName && !envName) {
    await ensureServiceDetail(serviceName);
    state.selectedSourceType = null;
  } else if (view === 'workspace' && serviceName && envName) {
    const detail = await ensureServiceDetail(serviceName);
    syncWorkspaceSelection(detail);
  } else {
    state.selectedSourceType = null;
  }

  pushRoute();
  renderApp();
};

const applyHash = async () => {
  const parsed = parseHash();
  state.activeView = parsed.activeView;
  state.selectedServiceName = parsed.selectedServiceName;
  state.selectedEnvName = parsed.selectedEnvName;
  state.selectedRequestId = parsed.selectedRequestId ?? null;
  state.sourceDetailMode = 'view';

  if (parsed.activeView === 'workspace' && parsed.selectedServiceName) {
    const detail = await ensureServiceDetail(parsed.selectedServiceName);
    if (parsed.selectedEnvName) {
      syncWorkspaceSelection(detail);
    } else {
      state.selectedSourceType = null;
    }
  }

  renderApp();
};

window.addEventListener('hashchange', () => applyHash());

const escapeHtml = (value) =>
  String(value)
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#39;');

const loadJson = async (name) => {
  const response = await fetch(`./data/${name}`);
  if (!response.ok) {
    throw new Error(`Failed to load ${name}`);
  }
  return response.json();
};

const getSourceTypes = (environment) => Object.keys(environment?.sources ?? {});
const countSources = (environment) => getSourceTypes(environment).length;

const getEnvironmentGroups = (service) =>
  envStageOrder.map((stage) => {
    const environments = service.environments?.[stage] ?? [];
    return {
      stage,
      label: envStageLabels[stage],
      environments,
      sourceCount: environments.reduce((total, env) => total + countSources(env), 0)
    };
  });

const getServiceSummary = (service) => {
  const groups = getEnvironmentGroups(service);
  return {
    environmentCount: groups.reduce((t, g) => t + g.environments.length, 0),
    sourceCount: groups.reduce((t, g) => t + g.sourceCount, 0),
    stages: groups.filter(({ environments }) => environments.length > 0).map(({ label }) => label)
  };
};

const getAllEnvironments = (service) =>
  getEnvironmentGroups(service).flatMap(({ stage, label, environments }) =>
    environments.map((env) => ({ ...env, stage, stageLabel: label }))
  );

const findEnvironmentRecord = (service, envName) =>
  getAllEnvironments(service).find((e) => e.name === envName) ?? null;

const getSourceItemCount = (type, source) => {
  if (type === 'envVariables') return Object.keys(source.values ?? {}).length;
  if (type === 'secretVariables') return source.items?.length ?? 0;
  if (type === 'helmSections') return source.length;
  if (type === 'kubernetesSecret') return Object.keys(source.values ?? {}).length;
  if (type === 'nfsFile') return 1;
  return 0;
};

const getSourceSummary = (type, source) => {
  const n = getSourceItemCount(type, source);
  if (type === 'helmSections') return `${n} configmap${n === 1 ? '' : 's'}`;
  if (type === 'secretVariables') return `${n} secret${n === 1 ? '' : 's'}`;
  if (type === 'envVariables') return `${n} variable${n === 1 ? '' : 's'}`;
  if (type === 'kubernetesSecret') return `${n} key${n === 1 ? '' : 's'}`;
  return '1 file';
};

const getInitialSelection = (detail) => {
  const first = getAllEnvironments(detail)[0] ?? null;
  return {
    selectedEnvName: first?.name ?? null,
    selectedSourceType: getSourceTypes(first)[0] ?? null
  };
};

const syncWorkspaceSelection = (detail) => {
  if (!detail) {
    state.selectedEnvName = null;
    state.selectedSourceType = null;
    return;
  }
  const env = findEnvironmentRecord(detail, state.selectedEnvName);
  if (!env) {
    const next = getInitialSelection(detail);
    state.selectedEnvName = next.selectedEnvName;
    state.selectedSourceType = next.selectedSourceType;
    return;
  }
  const available = getSourceTypes(env);
  if (!available.includes(state.selectedSourceType)) {
    state.selectedSourceType = available[0] ?? null;
  }
};

const ensureServiceDetail = async (serviceName) => {
  if (!serviceName) return null;
  if (state.serviceDetailErrors.has(serviceName)) return null;
  if (!state.serviceDetails.has(serviceName)) {
    try {
      state.serviceDetails.set(serviceName, await loadJson(`service-${serviceName}.json`));
    } catch (error) {
      state.serviceDetailErrors.set(serviceName, error.message);
      return null;
    }
  }
  return state.serviceDetails.get(serviceName);
};

const getSelectedServiceRecord = () =>
  state.services?.items.find((s) => s.name === state.selectedServiceName) ?? null;

const loadSelectedServiceDetail = async () => {
  const detail = await ensureServiceDetail(state.selectedServiceName);
  syncWorkspaceSelection(detail);
  return detail;
};

/* ── Sidebar ── */

const renderSidebar = (activeView) => `
  <aside class="sidebar">
    <div class="brand">
      <span class="brand-icon">${icons.cog}</span>
      <div class="brand-text">
        <h1>Config Center</h1>
        <p>Configuration Control Plane</p>
      </div>
    </div>
    <nav class="nav-section">
      <span class="nav-section-label">Navigation</span>
      <div class="nav-list" role="navigation" aria-label="Primary">
        ${navItems
    .map(
      ({ key, label, icon, badge }) => `
              <button class="nav-item ${key === activeView ? 'active' : ''}" data-view="${key}">
                ${icons[icon] ?? ''}
                <span>${label}</span>
                ${badge ? `<span class="nav-badge">${badge}</span>` : ''}
              </button>
            `
    )
    .join('')}
      </div>
    </nav>
    <div class="sidebar-footer">
      <div class="sidebar-footer-content">
        <span class="sidebar-footer-avatar">${icons.user}</span>
        <div>
          <strong>SRE Operator</strong>
          <span>Workspace -> service -> env -> source</span>
        </div>
      </div>
    </div>
  </aside>
`;

/* ── Overview ── */

const renderOverview = (data) => `
  <section class="page overview">
    <header class="page-header">
      <div>
        <span class="eyebrow">Control Plane</span>
        <h1>Overview</h1>
        <p>Operational snapshot across approvals, drift, failures, and sensitive access activity.</p>
      </div>
      <span class="refresh-meta">${icons.refresh} Updated just now</span>
    </header>

    <section class="hero-panel">
      <div class="hero-copy">
        <span class="eyebrow">Health</span>
        <div class="metric-grid">
          <article class="metric-card warn"><span>Pending Requests</span><strong>${data.health.pendingRequests}</strong><em>Awaiting approval</em></article>
          <article class="metric-card warn"><span>Open Drift</span><strong>${data.health.openDrift}</strong><em>Needs reconciliation</em></article>
          <article class="metric-card danger"><span>Failed Actions</span><strong>${data.health.failedActions}</strong><em>Requires retry</em></article>
          <article class="metric-card info"><span>Access Events</span><strong>${data.health.recentAccessEvents}</strong><em>Secret activity</em></article>
        </div>
      </div>
      <div class="hero-rail">
        <article class="stat-pill"><span>Services</span><strong>${data.assets.managedServices}</strong></article>
        <article class="stat-pill"><span>Environments</span><strong>${data.assets.totalEnvironments}</strong></article>
        <article class="stat-pill"><span>Sources</span><strong>${data.assets.configSources}</strong></article>
        <article class="stat-pill"><span>Secrets</span><strong>${data.assets.secretManagedItems}</strong></article>
      </div>
    </section>

    <section class="summary-row">
      <article class="summary-panel">
        <h2>Operational Summary</h2>
        <ul>
          <li>One failed write visible from the last action window.</li>
          <li>Two drift scopes remain open — triage before new edits.</li>
          <li>Secret access activity is within normal baseline.</li>
        </ul>
      </article>
      <article class="summary-panel">
        <h2>Coverage</h2>
        <ul>
          <li>Cloud Run and GKE source paths are both represented.</li>
          <li>Helm values, Secret Manager, K8s Secrets, and NFS files are discoverable.</li>
          <li>Workspace supports drill-down from service to environment to source detail.</li>
        </ul>
      </article>
    </section>
  </section>
`;

/* ── Service Card ── */

const renderServiceCard = (service, selectedServiceName) => {
  const isActive = service.name === selectedServiceName;
  const detail = state.serviceDetails.get(service.name);
  const summary = detail ? getServiceSummary(detail) : null;
  const coverage = summary ? summary.stages.join(' / ') : '—';
  const sourceCount = summary ? `${summary.sourceCount} sources` : '—';

  return `
    <button class="service-card ${isActive ? 'active' : ''}" data-service="${service.name}">
      <div class="service-head">
        <div>
          <strong>${service.name}</strong>
          <span>${service.owner}</span>
        </div>
        <span class="service-type">${service.deploymentType}</span>
      </div>
      <div class="service-meta">
        <div><strong>${service.owner}</strong><span>Owner</span></div>
        <div><strong>${sourceCount}</strong><span>Scope</span></div>
        <div><strong>${coverage}</strong><span>Coverage</span></div>
      </div>
    </button>
  `;
};

const renderServiceCardLg = (service) => {
  const detail = state.serviceDetails.get(service.name);
  const summary = detail ? getServiceSummary(detail) : null;

  const stageDots = envStageOrder.map((stage) => {
    const groups = detail ? (detail.environments?.[stage] ?? []) : [];
    const hasEnvs = groups.length > 0;
    return `<span class="stage-dot ${hasEnvs ? stage : 'empty'}" title="${envStageLabels[stage]}: ${groups.length} env(s)">${envStageLabels[stage]}</span>`;
  }).join('');

  return `
    <button class="service-row" data-service="${service.name}">
      <span class="service-row-icon">${icons.cube}</span>
      <span class="service-row-name">${service.name}</span>
      <span class="service-row-owner">${service.owner}</span>
      <span class="service-type">${service.deploymentType}</span>
      <span class="service-row-stages">${stageDots}</span>
      <span class="service-row-stat">${summary ? summary.environmentCount : '—'}<small>envs</small></span>
      <span class="service-row-stat">${summary ? summary.sourceCount : '—'}<small>sources</small></span>
      <span class="service-row-arrow">${icons.arrowLeft}</span>
    </button>
  `;
};

/* ── Breadcrumb ── */

const renderBreadcrumb = () => {
  const items = [{ label: 'Workspace', action: 'breadcrumb-services' }];

  if (state.selectedServiceName) {
    items.push({ label: state.selectedServiceName, action: 'breadcrumb-service' });
  }

  if (state.selectedEnvName) {
    items.push({ label: state.selectedEnvName, action: null });
  }

  return `
    <nav>
      <ol class="breadcrumb">
        ${items.map((item, i) => {
    const isLast = i === items.length - 1;
    return `<li>${isLast
      ? `<span class="current">${escapeHtml(item.label)}</span>`
      : `<button data-nav="${item.action}">${escapeHtml(item.label)}</button>`
      }</li>`;
  }).join('')}
      </ol>
    </nav>
  `;
};

/* ── Environment Groups ── */

const renderEnvGroups = (service, selectedEnvName) =>
  getEnvironmentGroups(service)
    .map(
      ({ stage, label, environments }) => `
        <section class="env-group">
          <header class="env-group-header">
            <div>
              <span class="eyebrow">${label}</span>
              <strong>${environments.length} env${environments.length === 1 ? '' : 's'}</strong>
            </div>
            <span>${stage.toUpperCase()}</span>
          </header>
          <div class="env-group-body">
            ${environments
          .map(
            (env) => `
                  <button class="env-row ${env.name === selectedEnvName ? 'active' : ''}" data-env="${env.name}">
                    <span>${env.name}</span>
                    <em>${countSources(env)} sources</em>
                  </button>
                `
          )
          .join('') || '<div class="empty-group">No environments configured</div>'}
          </div>
        </section>
      `
    )
    .join('');

/* ── Data Rendering ── */

const renderDataTable = (entries) => `
  <div class="preview-table">
    ${entries
    .map(
      ([key, value]) => `
          <div class="preview-row">
            <span>${escapeHtml(key)}</span>
            <code>${escapeHtml(value)}</code>
          </div>
        `
    )
    .join('')}
  </div>
`;

const renderSourcePreview = (type, source) => {
  if (type === 'envVariables') {
    const values = source.editModel ?? source.values ?? {};
    const entries = Object.entries(values);
    return `
      <div class="secret-vars-table">
        <div class="secret-vars-header" style="grid-template-columns: 1.4fr 2fr;">
          <span>Key</span>
          <span>Value</span>
        </div>
        ${entries.map(([key, val]) => `
          <div class="secret-vars-row" style="grid-template-columns: 1.4fr 2fr;">
            <span class="secret-vars-key">${escapeHtml(key)}</span>
            <code class="secret-vars-plain">${escapeHtml(val ?? '')}</code>
          </div>
        `).join('')}
      </div>
    `;
  }

  if (type === 'secretVariables') {
    const items = source.items ?? source.editModel ?? [];
    return `
      <div class="secret-vars-table">
        <div class="secret-vars-header">
          <span>Key</span>
          <span>Value</span>
          <span>Secret Manager Name</span>
        </div>
        ${items.map((item) => {
      const val = item.currentValue ?? item.version ?? '';
      const isMasked = typeof val === 'string' && val.startsWith('<masked:');
      return `
            <div class="secret-vars-row">
              <span class="secret-vars-key">${escapeHtml(item.name)}</span>
              <span class="secret-vars-value ${isMasked ? 'masked' : ''}">${isMasked
          ? `${LOCK_ICON}<span>••••••••</span>`
          : `<code>${escapeHtml(val)}</code>`
        }</span>
              <span class="secret-vars-secret" title="${escapeHtml(item.generatedSecretName ?? item.secret ?? '')}">${escapeHtml(item.generatedSecretName ?? item.secret ?? '')}${item.version ? ` <em>· ${escapeHtml(item.version)}</em>` : ''}</span>
            </div>
          `;
    }).join('')}
      </div>
    `;
  }

  if (type === 'helmSections') {
    const sections = Array.isArray(source) ? source : (source.editModel ? [source.editModel] : [source]);
    const toYaml = (data) => Object.entries(data ?? {})
      .map(([k, v]) => `${k}: ${JSON.stringify(v)}`)
      .join('\n') || '# (empty)';
    return `
      <div class="helm-sections-list">
        ${sections.map((sec) => `
          <div class="helm-section-block">
            <div class="helm-section-label">
              <strong>${escapeHtml(sec.name ?? 'configmap.data')}</strong>
              <span>${Object.keys(sec.data ?? {}).length} key${Object.keys(sec.data ?? {}).length === 1 ? '' : 's'}</span>
            </div>
            <textarea class="source-textarea helm-readonly" readonly spellcheck="false">${escapeHtml(toYaml(sec.data))}</textarea>
          </div>
        `).join('')}
      </div>
    `;
  }

  if (type === 'kubernetesSecret') {
    const values = source.editModel ?? source.values ?? {};
    const entries = Object.entries(values);
    return `
      <div class="secret-table">
        ${entries.map(([key, val]) => {
      const isMasked = typeof val === 'string' && val.startsWith('<masked:');
      return `
            <div class="secret-row">
              <span class="secret-key" title="${escapeHtml(key)}">${escapeHtml(key)}</span>
              ${isMasked
          ? `<span class="secret-value masked" title="${escapeHtml(val)}">${LOCK_ICON}<span>••••••••</span></span>`
          : `<code class="secret-value plain">${escapeHtml(val)}</code>`}
            </div>
          `;
    }).join('')}
      </div>
    `;
  }

  const fileContent = source.content ?? source.editModel ?? '';
  const fileName = source.name ?? source.title ?? 'config';
  const lineCount = fileContent.split('\n').length;
  return `
    <div class="preview-file">
      <div class="preview-file-meta">
        <strong>${escapeHtml(fileName)}</strong>
        <span>${lineCount} line${lineCount === 1 ? '' : 's'}</span>
      </div>
      <textarea class="source-textarea nfs-readonly" readonly spellcheck="false">${escapeHtml(fileContent)}</textarea>
    </div>
  `;
};

/* ── Source Detail Modes ── */

const sourceDetailModeLabels = { view: 'View', edit: 'Edit', preview: 'Diff Preview', history: 'History', restore: 'Restore', submitted: 'Submitted' };

const sourceDetailActionLabels = {
  envVariables: 'Manage Env Variables',
  secretVariables: 'Manage Secret Variables',
  helmSections: 'Manage Config Section',
  kubernetesSecret: 'Manage Secret Values',
  nfsFile: 'Manage Config File'
};

const sourceDetailEditLabels = {
  envVariables: 'Add Variable',
  secretVariables: 'Add Secret Variable',
  helmSections: 'Edit Helm ConfigMap',
  kubernetesSecret: 'Update Secret Key',
  nfsFile: 'Edit NFS Config File'
};

const cloneData = (value) => JSON.parse(JSON.stringify(value));
const getSourceDetailActionLabel = (type) => sourceDetailActionLabels[type] ?? 'Manage Source';
const getSourceDetailEditLabel = (type) => sourceDetailEditLabels[type] ?? 'Edit Source';

const getSourceContextKey = () =>
  [state.selectedServiceName, state.selectedEnvName, state.selectedSourceType].filter(Boolean).join('::');

const getHelmSelectedSection = (source) => source?.[0] ?? { name: 'configmap[main].data', data: {} };

const getNextRequestId = () => {
  const nextNumber = MOCK_REQUESTS.reduce((max, req) => {
    const match = /^REQ-(\d+)$/.exec(req.id);
    return match ? Math.max(max, Number(match[1])) : max;
  }, 0) + 1;
  return `REQ-${String(nextNumber).padStart(3, '0')}`;
};

const getSubmittedChanges = (type, draft) => {
  if (type === 'helmSections') {
    return buildAllHelmChanges(draft).flatMap(({ changes }) => changes);
  }
  return draft.changes ?? [];
};

const buildSubmissionReceipt = (type, draft) => {
  const serviceName = state.selectedServiceName ?? 'service';
  const envName = state.selectedEnvName ?? 'env';
  const sourceLabel = sourceTypeMeta[type]?.title ?? draft.title;
  const changes = getSubmittedChanges(type, draft);
  const requestId = getNextRequestId();
  const requestNumber = Number(requestId.split('-')[1] ?? 0);
  const title = `${serviceName} / ${envName} / ${sourceLabel}`;
  const summary = changes.length === 0
    ? 'No net content changes detected, but the approval handoff is still queued for review.'
    : `${changes.length} change${changes.length === 1 ? '' : 's'} captured from the workspace draft.`;
  return {
    requestId,
    status: 'pending',
    serviceName,
    envName,
    sourceType: type,
    sourceLabel,
    workflowId: `wf-${type}-${serviceName}-${envName}`.toLowerCase().replace(/[^a-z0-9-]/g, '-'),
    workflowType: 'config_change',
    slackChannelId: 'C01234567',
    title,
    details: {
      service: serviceName,
      environment: envName,
      source_type: type,
      summary,
      change_count: changes.length
    },
    slackThreadTs: `${1713024000 + requestNumber * 60}.000000`,
    changeCount: changes.length,
    submittedAt: new Date().toISOString(),
    routeSummary: `Workspace -> ${serviceName} -> ${envName} -> ${sourceLabel} -> Requests`,
    nextStepSummary: 'Awaiting reviewer approval in Slack before the current workspace change can be applied.',
    changes
  };
};

const renderApprovalPathContext = (receipt) => `
  <section class="approval-context">
    <div class="approval-context-head">
      <div>
        <span class="eyebrow">Approval handoff</span>
        <h4>Slack request payload</h4>
        <p>This prototype shows the request that would be created for the third-party approval service.</p>
      </div>
      <span class="badge subtle">POST /api/v1/approval-requests</span>
    </div>
    <div class="approval-context-grid">
      <article>
        <span>workflow_id</span>
        <strong>${escapeHtml(receipt.workflowId)}</strong>
      </article>
      <article>
        <span>workflow_type</span>
        <strong>${escapeHtml(receipt.workflowType)}</strong>
      </article>
      <article>
        <span>slack_channel_id</span>
        <strong>${escapeHtml(receipt.slackChannelId)}</strong>
      </article>
      <article class="approval-context-wide">
        <span>title</span>
        <strong>${escapeHtml(receipt.title)}</strong>
      </article>
      <article class="approval-context-wide">
        <span>details.summary</span>
        <strong>${escapeHtml(receipt.details?.summary ?? '')}</strong>
      </article>
    </div>
  </section>
`;

/* ── Draft Management ── */

const createSourceDraft = (type, source, environmentName) => {
  if (type === 'envVariables' || type === 'kubernetesSecret') {
    const values = cloneData(source.values ?? {});
    const rows = Object.entries(values).map(([key, value], i) => ({ id: `${type}-${i}`, key, value, deleted: false }));
    return {
      type,
      title: type === 'envVariables' ? 'Cloud Run Env Variables' : 'Kubernetes Secret',
      manageLabel: getSourceDetailActionLabel(type),
      editHeadline: type === 'envVariables' ? 'Add Variable' : 'Update Secret Key',
      note: type === 'envVariables'
        ? 'Edit variable keys and values inline. Add or remove rows before previewing.'
        : 'Edit the key list while values remain masked.',
      previewLead: type === 'envVariables'
        ? 'Review add/edit/delete changes before submitting for approval.'
        : 'Review masked key-list changes before approval.',
      rows,
      nextRowId: rows.length,
      sourceRows: Object.entries(values).map(([key, value]) => ({ key, value })),
      sourceFile: source,
      editModel: values
    };
  }

  if (type === 'secretVariables') {
    const items = cloneData(source.items ?? []);
    const rows = items.map((item, i) => ({
      id: `secret-${i}`,
      name: item.name,
      secret: item.secret,
      version: item.version ?? 'latest',
      currentValue: item.currentValue ?? item.version ?? 'latest',
      generatedSecretName: `${environmentName ?? 'env'}-${item.name.toLowerCase()}-latest`,
      deleted: false
    }));
    return {
      type,
      title: 'Cloud Run Secret Variables',
      manageLabel: getSourceDetailActionLabel(type),
      editHeadline: 'Add Secret Variable',
      note: 'Update, add, or remove secret variables staged with secret-variable semantics.',
      previewLead: 'Review generated secret names and variable changes before approval.',
      generatedSecretNote: `Secret names follow pattern: ${environmentName ?? 'env'}-<variable>-latest`,
      rows,
      nextRowId: rows.length,
      sourceRows: items,
      sourceFile: source,
      editModel: rows
    };
  }

  if (type === 'helmSections') {
    const section = getHelmSelectedSection(source);
    const sectionRows = Object.entries(section.data ?? {}).map(([key, value], i) => ({
      id: `helm-${i}`, key, value, deleted: false
    }));
    const toYaml = (data) => Object.entries(data ?? {}).map(([k, v]) => `${k}: ${JSON.stringify(v)}`).join('\n') || '';
    const allSections = Array.isArray(source) ? source : [source];
    const helmYamlMap = new Map(allSections.map((sec) => [sec.name, toYaml(sec.data)]));
    const helmOriginalData = new Map(allSections.map((sec) => [sec.name, { ...sec.data }]));
    return {
      type,
      title: 'Helm ConfigMaps',
      manageLabel: getSourceDetailActionLabel(type),
      editHeadline: 'Edit Helm ConfigMap',
      note: 'Edit one configmap section instead of the full values file.',
      previewLead: 'Preview shows only the section that changed.',
      sectionName: section.name,
      rows: sectionRows,
      nextRowId: sectionRows.length,
      sourceRows: sectionRows.map(({ key, value }) => ({ key, value })),
      sourceFile: source,
      helmYamlMap,
      helmOriginalData,
      editModel: { name: section.name, data: Object.fromEntries(sectionRows.map((r) => [r.key, r.value])) }
    };
  }

  const content = String(source.content ?? '');
  return {
    type,
    title: 'NFS Config File',
    manageLabel: getSourceDetailActionLabel(type),
    editHeadline: 'Edit NFS Config File',
    note: 'Edit the whole file while preserving masked placeholders.',
    previewLead: 'Preview keeps masked placeholders intact and shows the whole-file diff.',
    content,
    sourceContent: content,
    sourceFile: source,
    editModel: content
  };
};

const getSourceDraft = (type, source, environmentName) => {
  const key = `${getSourceContextKey()}::${type}`;
  if (!state.sourceDrafts.has(key)) {
    state.sourceDrafts.set(key, createSourceDraft(type, source, environmentName));
  }
  return syncSourceDraft(type, state.sourceDrafts.get(key));
};

const discardSourceDraft = (type) => {
  state.sourceDrafts.delete(`${getSourceContextKey()}::${type}`);
};

const getActiveDraftRows = (draft) => (draft.rows ?? []).filter((r) => !r.deleted);

const setDraftRowField = (draft, rowId, field, value) => {
  const row = draft.rows?.find((r) => r.id === rowId);
  if (row) row[field] = value;
};

const addDraftRow = (draft, type) => {
  const id = `${type}-${draft.nextRowId++}`;
  if (!draft.rows) draft.rows = [];
  if (type === 'secretVariables') {
    draft.rows.push({
      id,
      name: `NEW_SECRET_${draft.nextRowId}`,
      secret: `${state.selectedEnvName ?? 'env'}_generated_secret`,
      version: 'latest',
      currentValue: '',
      generatedSecretName: `${state.selectedEnvName ?? 'env'}-new-secret-${draft.nextRowId}`,
      deleted: false
    });
    return;
  }
  draft.rows.push({
    id,
    key: type === 'helmSections' ? `config.newKey${draft.nextRowId}` : `NEW_VAR_${draft.nextRowId}`,
    value: '',
    deleted: false
  });
};

const deleteDraftRow = (draft, rowId) => {
  const row = draft.rows?.find((r) => r.id === rowId);
  if (row) row.deleted = true;
};

const updateNfsDraftContent = (draft, value) => {
  draft.content = value;
};

const parseHelmYamlText = (text) => {
  const result = {};
  for (const line of (text ?? '').split('\n')) {
    const trimmed = line.trim();
    if (!trimmed || trimmed.startsWith('#')) continue;
    const sep = trimmed.indexOf(':');
    if (sep < 0) continue;
    const k = trimmed.slice(0, sep).trim();
    let v = trimmed.slice(sep + 1).trim();
    try { v = JSON.parse(v); } catch { /* keep as string */ }
    if (k) result[k] = String(v);
  }
  return result;
};

const buildAllHelmChanges = (draft) => {
  if (!draft.helmOriginalData || !draft.helmYamlMap) return [];
  const results = [];
  for (const [sectionName, origData] of draft.helmOriginalData) {
    const currentData = parseHelmYamlText(draft.helmYamlMap.get(sectionName) ?? '');
    const orig = Object.fromEntries(Object.entries(origData).map(([k, v]) => [k, String(v)]));
    const changes = [
      ...Object.entries(currentData)
        .filter(([k]) => !(k in orig))
        .map(([k, v]) => ({ kind: 'add', label: k, to: v })),
      ...Object.entries(currentData)
        .filter(([k, v]) => k in orig && orig[k] !== v)
        .map(([k, v]) => ({ kind: 'update', label: k, from: orig[k], to: v })),
      ...Object.keys(orig)
        .filter((k) => !(k in currentData))
        .map((k) => ({ kind: 'delete', label: k, from: orig[k] }))
    ];
    if (changes.length > 0) {
      const originalYaml = Object.entries(origData).map(([k, v]) => `${k}: ${JSON.stringify(String(v))}`).join('\n');
      results.push({ sectionName, changes, currentYaml: draft.helmYamlMap.get(sectionName) ?? '', originalYaml });
    }
  }
  return results;
};

/* ── Key-Value Diff (Env / Secret Variables) ── */

/* keep the inline +/- diff for Drift display */
const renderKvDiffInline = (changes, getSecretName = null) => {
  const hasSecretCol = typeof getSecretName === 'function';
  const colStyle = hasSecretCol
    ? 'grid-template-columns: 1rem 1.4fr 1fr 2fr'
    : 'grid-template-columns: 1rem 1.4fr 2fr';

  if (changes.length === 0) {
    return `<p class="source-note subtle">No changes detected.</p>`;
  }

  const rows = changes.flatMap(({ kind, label, from, to }) => {
    const secretCell = hasSecretCol
      ? `<span class="secret-vars-secret">${escapeHtml(getSecretName(label) ?? '')}</span>`
      : '';
    if (kind === 'add') {
      return [`
        <div class="secret-vars-row kv-diff-add" style="${colStyle};">
          <span class="kv-diff-sign">+</span>
          <span class="secret-vars-key">${escapeHtml(label)}</span>
          <span class="kv-diff-val">${escapeHtml(to ?? '')}</span>
          ${secretCell}
        </div>
      `];
    }
    if (kind === 'delete') {
      return [`
        <div class="secret-vars-row kv-diff-remove" style="${colStyle};">
          <span class="kv-diff-sign">−</span>
          <span class="secret-vars-key">${escapeHtml(label)}</span>
          <span class="kv-diff-val">${escapeHtml(from ?? '')}</span>
          ${secretCell}
        </div>
      `];
    }
    return [
      `<div class="secret-vars-row kv-diff-remove" style="${colStyle};">
        <span class="kv-diff-sign">−</span>
        <span class="secret-vars-key">${escapeHtml(label)}</span>
        <span class="kv-diff-val">${escapeHtml(from ?? '')}</span>
        ${secretCell}
      </div>`,
      `<div class="secret-vars-row kv-diff-add" style="${colStyle};">
        <span class="kv-diff-sign">+</span>
        <span class="secret-vars-key">${escapeHtml(label)}</span>
        <span class="kv-diff-val">${escapeHtml(to ?? '')}</span>
        ${secretCell}
      </div>`
    ];
  });

  const headerColStyle = hasSecretCol
    ? 'grid-template-columns: 1rem 1.4fr 1fr 2fr'
    : 'grid-template-columns: 1rem 1.4fr 2fr';

  return `
    <div class="secret-vars-table kv-diff-table">
      <div class="secret-vars-header" style="${headerColStyle};">
        <span></span><span>Key</span><span>Value</span>
        ${hasSecretCol ? '<span>Secret Manager Name</span>' : ''}
      </div>
      ${rows.join('')}
    </div>
  `;
};

/* 3-column review table: Key (with badge) | Current Value | Change | [Secret Manager Name] */
const renderKvReviewTable = (changes, getSecretName = null) => {
  const hasSecretCol = typeof getSecretName === 'function';

  if (changes.length === 0) {
    return `<p class="source-note subtle">No changes detected.</p>`;
  }

  const KIND_CLASS = { add: 'success', update: 'kv-update', delete: 'danger' };
  const KIND_LABEL = { add: 'ADD', update: 'UPDATE', delete: 'DELETE' };

  const renderVal = (val) => {
    if (val === null || val === undefined || val === '') return `<span class="kv-empty">—</span>`;
    if (typeof val === 'string' && val.startsWith('<masked:')) {
      return `<span class="secret-vars-value masked">${LOCK_ICON}<span>••••••••</span></span>`;
    }
    return `<code class="kv-code">${escapeHtml(val)}</code>`;
  };

  const colStyle = hasSecretCol
    ? 'grid-template-columns: 2fr 1.5fr 1.5fr 2fr'
    : 'grid-template-columns: 2fr 1.5fr 1.5fr';

  return `
    <div class="secret-vars-table kv-review-table">
      <div class="secret-vars-header" style="${colStyle};">
        <span>Key</span>
        <span>当前值</span>
        <span>变更</span>
        ${hasSecretCol ? '<span>Secret Manager Name</span>' : ''}
      </div>
      ${changes.map(({ kind, label, from, to }) => {
    const secretCell = hasSecretCol
      ? `<span class="secret-vars-secret" title="${escapeHtml(getSecretName(label) ?? '')}">${escapeHtml(getSecretName(label) ?? '')}</span>`
      : '';
    const toDisplay = kind === 'delete'
      ? `<span class="kv-deleted">已删除</span>`
      : renderVal(to);
    return `
          <div class="kv-review-row kv-review-${kind}" style="${colStyle};">
            <span class="kv-review-key">
              ${escapeHtml(label)}
              <span class="badge ${KIND_CLASS[kind]} kv-kind-badge">${KIND_LABEL[kind]}</span>
            </span>
            <span class="kv-review-cell">${renderVal(from)}</span>
            <span class="kv-review-cell kv-to-cell">${toDisplay}</span>
            ${secretCell}
          </div>
        `;
  }).join('')}
    </div>
  `;
};

/* alias for backward compat in Drift page */
const renderKvDiff = renderKvDiffInline;

const renderHelmDiff = (originalYaml, newYaml) => {
  const parseToKeyLines = (yaml) => (yaml ?? '').split('\n')
    .filter((l) => l.trim() && !l.trim().startsWith('#'))
    .map((line) => {
      const sep = line.indexOf(':');
      return { key: sep >= 0 ? line.slice(0, sep).trim() : line.trim(), line: line.trim() };
    });

  const origItems = parseToKeyLines(originalYaml);
  const newItems = parseToKeyLines(newYaml);
  const origMap = new Map(origItems.map(({ key, line }) => [key, line]));
  const newMap = new Map(newItems.map(({ key, line }) => [key, line]));

  const allKeys = [...origItems.map((p) => p.key)];
  for (const { key } of newItems) {
    if (!origMap.has(key)) allKeys.push(key);
  }

  const diffLines = [];
  for (const key of allKeys) {
    const origLine = origMap.get(key);
    const newLine = newMap.get(key);
    if (origLine && newLine && origLine === newLine) {
      diffLines.push({ type: 'context', text: origLine });
    } else {
      if (origLine) diffLines.push({ type: 'remove', text: origLine });
      if (newLine) diffLines.push({ type: 'add', text: newLine });
    }
  }

  const lineHtml = diffLines.map(({ type, text }) => {
    const prefix = type === 'add' ? '+' : type === 'remove' ? '-' : ' ';
    return `<div class="diff-line diff-${type}"><span class="diff-prefix">${prefix}</span><span>${escapeHtml(text)}</span></div>`;
  }).join('');

  return `<div class="diff-block">${lineHtml}</div>`;
};

const buildSourceChanges = (type, draft) => {
  if (type === 'nfsFile') {
    return [{ kind: 'update', label: 'file.content', from: draft.sourceContent ?? '', to: draft.content ?? '' }];
  }
  const activeRows = getActiveDraftRows(draft);
  const originals = new Map((draft.sourceRows ?? []).map((r) => [r.key ?? r.name, r]));
  return [
    ...activeRows
      .filter((r) => !originals.has(r.key ?? r.name))
      .map((r) => ({ kind: 'add', label: r.key ?? r.name, to: r.value ?? r.currentValue ?? r.secret })),
    ...activeRows
      .filter((r) => originals.has(r.key ?? r.name))
      .map((r) => {
        const orig = originals.get(r.key ?? r.name);
        const before = orig.value ?? orig.currentValue ?? orig.secret;
        const after = r.value ?? r.currentValue ?? r.secret;
        return before !== after ? { kind: 'update', label: r.key ?? r.name, from: before, to: after } : null;
      })
      .filter(Boolean),
    ...Array.from(originals.entries())
      .filter(([key]) => !activeRows.some((r) => (r.key ?? r.name) === key))
      .map(([key, r]) => ({ kind: 'delete', label: key, from: r.value ?? r.currentValue ?? r.secret }))
  ];
};

const syncSourceDraft = (type, draft) => {
  if (type === 'nfsFile') {
    draft.editModel = draft.content;
    draft.changes = buildSourceChanges(type, draft);
    return draft;
  }

  if (type === 'envVariables' || type === 'kubernetesSecret') {
    const activeRows = getActiveDraftRows(draft);
    draft.editModel = Object.fromEntries(
      activeRows.map((row) => [row.key, row.value])
    );
    draft.changes = buildSourceChanges(type, draft);
    return draft;
  }

  if (type === 'secretVariables') {
    draft.editModel = getActiveDraftRows(draft).map((row) => ({
      name: row.name,
      secret: row.secret,
      version: row.version,
      currentValue: row.currentValue,
      generatedSecretName: row.generatedSecretName
    }));
    draft.changes = buildSourceChanges(type, draft);
    return draft;
  }

  const activeRows = getActiveDraftRows(draft);
  draft.editModel = {
    name: draft.sectionName ?? draft.title,
    data: Object.fromEntries(activeRows.map((row) => [row.key, row.value]))
  };
  draft.changes = buildSourceChanges(type, draft);
  return draft;
};

/* ── Editor Row Rendering ── */

const renderDraftRows = (type, draft, options = {}) => {
  const { includeSecretName = false, keyLabel = 'Key', valueLabel = 'Value' } = options;
  return getActiveDraftRows(draft)
    .map(
      (row) => `
        <div class="editor-row">
          <div class="editor-row-head">
            <strong>${escapeHtml(row.key ?? row.name ?? 'New')}</strong>
            <button class="ghost-button" data-source-action="delete-row" data-row-id="${row.id}">Remove</button>
          </div>
          <div class="editor-inline">
            <span>${escapeHtml(keyLabel)}</span>
            <input data-draft-type="${type}" data-draft-row="${row.id}" data-draft-field="${type === 'secretVariables' ? 'name' : 'key'}" value="${escapeHtml(row.key ?? row.name ?? '')}" />
          </div>
          ${includeSecretName
          ? `<div class="editor-inline"><span>Generated secret</span><code>${escapeHtml(row.generatedSecretName ?? row.secret ?? '')}</code></div>`
          : ''}
          <div class="editor-inline">
            <span>${escapeHtml(valueLabel)}</span>
            <input data-draft-type="${type}" data-draft-row="${row.id}" data-draft-field="${type === 'secretVariables' ? 'currentValue' : 'value'}" value="${escapeHtml(row.currentValue ?? row.value ?? '')}" />
          </div>
        </div>
      `
    )
    .join('');
};

const renderKubernetesSecretEditor = (draft) => {
  const rows = getActiveDraftRows(draft);
  return `
    <div class="secret-table">
      <div class="secret-row secret-edit-header" style="grid-template-columns: 2fr 1.5fr 2rem;">
        <span>Key</span>
        <span>Value</span>
        <span></span>
      </div>
      ${rows.map((row) => `
        <div class="secret-row" style="grid-template-columns: 2fr 1.5fr 2rem;">
          <span class="secret-key" title="${escapeHtml(row.key ?? '')}">${escapeHtml(row.key ?? 'New Key')}</span>
          <input
            class="secret-vars-input masked-input"
            data-draft-type="kubernetesSecret"
            data-draft-row="${row.id}"
            data-draft-field="value"
            value="${escapeHtml(row.value ?? '')}"
            placeholder="••••••••"
          />
          <button class="icon-btn" title="Remove" data-source-action="delete-row" data-row-id="${row.id}">×</button>
        </div>
      `).join('')}
    </div>
    <button class="ghost-button" data-source-action="add-row">+ Add Key</button>
  `;
};


const renderEnvVarsTableEditor = (draft) => {
  const rows = getActiveDraftRows(draft);
  return `
    <div class="secret-vars-table">
      <div class="secret-vars-header" style="grid-template-columns: 1.4fr 2fr 2rem;">
        <span>Key</span>
        <span>Value</span>
        <span></span>
      </div>
      ${rows.map((row) => `
        <div class="secret-vars-row" style="grid-template-columns: 1.4fr 2fr 2rem;">
          <span class="secret-vars-key">${escapeHtml(row.key ?? '')}</span>
          <input
            class="secret-vars-input"
            data-draft-type="envVariables"
            data-draft-row="${row.id}"
            data-draft-field="value"
            value="${escapeHtml(row.value ?? '')}"
            placeholder="(empty)"
          />
          <button class="icon-btn" title="Remove" data-source-action="delete-row" data-row-id="${row.id}">×</button>
        </div>
      `).join('')}
    </div>
    <button class="ghost-button" data-source-action="add-row">+ Add Variable</button>
  `;
};

const renderSecretVarsTableEditor = (draft) => {
  const rows = getActiveDraftRows(draft);
  return `
    <div class="secret-vars-table">
      <div class="secret-vars-header" style="grid-template-columns: 1.4fr 1fr 2fr 2rem;">
        <span>Key</span>
        <span>Value</span>
        <span>Secret Manager Name</span>
        <span></span>
      </div>
      ${rows.map((row) => {
    const secretName = escapeHtml(row.generatedSecretName ?? row.secret ?? '');
    const isMasked = typeof (row.currentValue ?? '') === 'string' && (row.currentValue ?? '').startsWith('<masked:');
    return `
          <div class="secret-vars-row" style="grid-template-columns: 1.4fr 1fr 2fr 2rem;">
            <span class="secret-vars-key">${escapeHtml(row.name ?? row.key ?? '')}</span>
            <input
              class="secret-vars-input${isMasked ? ' masked-input' : ''}"
              data-draft-type="secretVariables"
              data-draft-row="${row.id}"
              data-draft-field="currentValue"
              value="${escapeHtml(row.currentValue ?? '')}"
              placeholder="••••••••"
            />
            <span class="secret-vars-secret" title="${secretName}">${secretName}${row.version ? ` <em>· ${escapeHtml(row.version)}</em>` : ''}</span>
            <button class="icon-btn" title="Remove" data-source-action="delete-row" data-row-id="${row.id}">×</button>
          </div>
        `;
  }).join('')}
    </div>
    <button class="ghost-button" data-source-action="add-row">+ Add Secret Variable</button>
  `;
};

const renderSourceChangeList = (changes) => `
  <div class="change-list">
    ${changes
    .map(
      (c) => `
          <div class="change-row ${c.kind}">
            <span class="change-kind">${escapeHtml(c.kind)}</span>
            <strong>${escapeHtml(c.label)}</strong>
            <span class="change-from">${escapeHtml(c.from ?? '')}</span>
            <span class="change-to">${escapeHtml(c.to ?? '')}</span>
          </div>
        `
    )
    .join('')}
  </div>
`;

/* ── Source Detail States ── */

const renderSourceViewState = (type, source, draft) => `
  <div class="source-detail">
    <div class="source-detail-header">
      <div>
        <span class="eyebrow">Source</span>
        <h3>${escapeHtml(draft.title)}</h3>
        <p>${getSourceSummary(type, source)} in current state.</p>
      </div>
      <span class="mode-badge mode-view">${sourceDetailModeLabels.view}</span>
    </div>
    <div class="action-row">
      <button class="primary" data-source-action="manage">${escapeHtml(draft.manageLabel)}</button>
      <button data-source-action="history">History</button>
      <button data-source-action="source-restore">Restore</button>
    </div>
    ${type === 'kubernetesSecret' || type === 'nfsFile' ? '<span class="badge subtle">Example fixture</span>' : ''}
    ${renderSourcePreview(type, source)}
  </div>
`;

const renderSourceHistoryState = (type, source, draft, isRestoreMode = false) => {
  const modeLabel = isRestoreMode ? 'Restore' : 'History';
  const modeBadgeClass = isRestoreMode ? 'mode-edit' : 'mode-view';
  const restoreBanner = isRestoreMode ? `
    <div class="restore-banner">
      ${icons.shield}
      <div>
        <strong>Restore overwrites live configuration.</strong>
        <p>Each restore job requires approval and creates a permanent audit entry. Verify the target state carefully before proceeding.</p>
      </div>
    </div>
  ` : '';

  const rows = MOCK_SOURCE_HISTORY.map((entry) => {
    const isExpanded = state.expandedHistoryId === entry.id;
    const hasChanges = entry.changes.length > 0;
    return `
      <div class="history-item ${isExpanded ? 'expanded' : ''}">
        <div class="history-item-header">
          <div class="history-item-meta">
            <span class="history-item-summary">${escapeHtml(entry.summary)}</span>
            <span class="history-item-who">${escapeHtml(entry.changedBy.split('@')[0])} · ${fmtDate(entry.changedAt)}${entry.requestId ? ` · <span class="badge subtle">${escapeHtml(entry.requestId)}</span>` : ''}</span>
          </div>
          <div class="history-item-actions">
            ${hasChanges ? `<button class="ghost-button" data-history-toggle="${escapeHtml(entry.id)}">${isExpanded ? 'Hide' : 'Detail'}</button>` : `<span class="history-item-initial">Initial state</span>`}
            ${isRestoreMode && hasChanges ? `<button class="primary" data-history-restore="${escapeHtml(entry.id)}">Restore</button>` : ''}
          </div>
        </div>
        ${isExpanded ? `<div class="history-diff">${renderKvDiffInline(entry.changes)}</div>` : ''}
      </div>
    `;
  }).join('');

  return `
    <div class="source-detail">
      <div class="source-detail-header">
        <div>
          <span class="eyebrow">${modeLabel}</span>
          <h3>${escapeHtml(draft.title)}</h3>
          <p>${MOCK_SOURCE_HISTORY.length} change events</p>
        </div>
        <span class="mode-badge ${modeBadgeClass}">${modeLabel}</span>
      </div>
      <div class="action-row">
        <button data-source-action="cancel">${icons.arrowLeft} Back to source</button>
      </div>
      ${restoreBanner}
      <div class="history-list">
        ${rows}
      </div>
    </div>
  `;
};

const renderHelmYamlEditors = (draft) => {
  const sections = Array.isArray(draft.sourceFile) ? draft.sourceFile : [draft.sourceFile];
  return `
    <div class="helm-sections-list">
      ${sections.map((sec) => {
    const isLastEdited = sec.name === draft.sectionName;
    const yamlText = draft.helmYamlMap?.get(sec.name) ?? '';
    const currentData = draft.helmOriginalData?.get(sec.name) ?? sec.data ?? {};
    const keyCount = Object.keys(currentData).length;
    return `
          <div class="helm-section-block">
            <div class="helm-section-label">
              <strong>${escapeHtml(sec.name)}</strong>
              <span>${keyCount} key${keyCount === 1 ? '' : 's'}</span>
              ${isLastEdited ? '<span class="badge primary-soft">last edited</span>' : ''}
            </div>
            <textarea
              class="source-textarea"
              spellcheck="false"
              data-draft-type="helmSections"
              data-draft-field="helm-yaml"
              data-draft-section="${escapeHtml(sec.name)}"
            >${escapeHtml(yamlText)}</textarea>
          </div>
        `;
  }).join('')}
    </div>
  `;
};

const renderSourceEditState = (type, source, draft) => {
  const editorContent = type === 'nfsFile'
    ? `<textarea class="source-textarea" spellcheck="false" data-draft-type="${type}" data-draft-field="content">${escapeHtml(draft.content)}</textarea>`
    : type === 'secretVariables'
      ? renderSecretVarsTableEditor(draft)
      : type === 'helmSections'
        ? renderHelmYamlEditors(draft)
        : type === 'kubernetesSecret'
          ? renderKubernetesSecretEditor(draft)
          : type === 'envVariables'
            ? renderEnvVarsTableEditor(draft)
            : `${renderDraftRows(type, draft, { keyLabel: 'Variable', valueLabel: 'Value' })}<button class="ghost-button" data-source-action="add-row">+ Add Variable</button>`;

  return `
    <div class="source-detail">
      <div class="source-detail-header">
        <div>
          <span class="eyebrow">Editing</span>
          <h3>${escapeHtml(draft.title)}</h3>
          <p>${escapeHtml(draft.note)}</p>
        </div>
        <span class="mode-badge mode-edit">${sourceDetailModeLabels.edit}</span>
      </div>
      <div class="action-row">
        <button data-source-action="cancel">Cancel</button>
        <button class="primary" data-source-action="review">Review Changes</button>
      </div>
      ${draft.changes.length > 0 && type !== 'secretVariables' && type !== 'envVariables' ? renderSourceChangeList(draft.changes) : ''}
      <div class="editor-shell">
        <div class="editor-hero">
          <strong>${escapeHtml(draft.editHeadline)}</strong>
          ${type === 'helmSections' ? `<span>${escapeHtml(draft.sectionName)}</span>` : ''}
          ${type === 'nfsFile' ? '<span>Masked placeholders are preserved.</span>' : ''}
          ${type === 'secretVariables' ? '<span>Generated secret names shown with env-scoped target.</span>' : ''}
        </div>
        ${editorContent}
      </div>
    </div>
  `;
};

const renderSourcePreviewState = (type, source, draft) => {
  const receiptPreview = buildSubmissionReceipt(type, draft);
  const previewHeader = `
    <div class="source-detail">
      <div class="source-detail-header">
        <div>
          <span class="eyebrow">Review</span>
          <h3>${escapeHtml(draft.title)}</h3>
          <p>${escapeHtml(draft.previewLead)}</p>
        </div>
        <span class="mode-badge mode-preview">${sourceDetailModeLabels.preview}</span>
      </div>`;

  const previewActions = `
      <div class="action-row">
        <button data-source-action="back">Back to Edit</button>
        <button data-source-action="cancel">Cancel</button>
        <button class="primary" data-source-action="submit">Submit for Approval</button>
      </div>
      ${renderSourceChangeList(draft.changes)}`;

  const previewActionsClean = `
      <div class="action-row">
        <button data-source-action="back">Back to Edit</button>
        <button data-source-action="cancel">Cancel</button>
        <button class="primary" data-source-action="submit">Submit for Approval</button>
      </div>`;

  if (type === 'nfsFile') {
    return `${previewHeader}${previewActions}
      ${renderApprovalPathContext(receiptPreview)}
      ${renderSourcePreview(type, { content: draft.editModel })}
    </div>`;
  }

  if (type === 'helmSections') {
    const allHelmChanges = buildAllHelmChanges(draft);
    const changedSectionsHtml = allHelmChanges.length > 0
      ? allHelmChanges.map(({ sectionName, changes, currentYaml, originalYaml }) => `
          <div class="helm-section-block">
            <div class="helm-section-label">
              <strong>${escapeHtml(sectionName)}</strong>
              <span class="badge warn">${changes.length} change${changes.length === 1 ? '' : 's'}</span>
            </div>
            ${renderHelmDiff(originalYaml, currentYaml)}
          </div>
        `).join('')
      : `<p class="source-note subtle">No changes detected across all configmap sections.</p>`;
    const previewActionsAll = `
      <div class="action-row">
        <button data-source-action="back">Back to Edit</button>
        <button data-source-action="cancel">Cancel</button>
        <button class="primary" data-source-action="submit">Submit for Approval</button>
      </div>`;
    return `${previewHeader}${previewActionsAll}
      ${renderApprovalPathContext(receiptPreview)}
      <div class="helm-sections-list">${changedSectionsHtml}</div>
    </div>`;
  }

  if (type === 'secretVariables') {
    const secretNameMap = new Map(
      [...(draft.sourceRows ?? []), ...getActiveDraftRows(draft)]
        .map((r) => [r.name ?? r.key, r.generatedSecretName ?? r.secret ?? ''])
    );
    return `${previewHeader}
      ${draft.generatedSecretNote ? `<p class="source-note subtle">${escapeHtml(draft.generatedSecretNote)}</p>` : ''}
      ${previewActionsClean}
      ${renderApprovalPathContext(receiptPreview)}
      ${renderKvReviewTable(draft.changes, (label) => secretNameMap.get(label) ?? '')}
    </div>`;
  }

  if (type === 'kubernetesSecret') {
    return `${previewHeader}${previewActions}
      ${renderApprovalPathContext(receiptPreview)}
      ${renderSourcePreview(type, { editModel: draft.editModel })}
    </div>`;
  }

  return `${previewHeader}${type === 'envVariables' ? previewActionsClean : previewActions}
    ${renderApprovalPathContext(receiptPreview)}
    ${type === 'envVariables' ? renderKvReviewTable(draft.changes) : renderSourcePreview(type, { editModel: draft.editModel })}
  </div>`;
};

const renderSourceSubmittedState = (type, source, draft) => {
  const receipt = state.sourceSubmission ?? buildSubmissionReceipt(type, draft);
  const serviceName = escapeHtml(receipt.serviceName);
  const envName = escapeHtml(receipt.envName);
  const sourceLabel = escapeHtml(receipt.sourceLabel);

  return `
    <div class="source-detail">
      <div class="source-detail-header">
        <div>
          <span class="eyebrow">Submitted</span>
          <h3>${escapeHtml(draft.title)}</h3>
          <p>Request ${escapeHtml(receipt.requestId)} was created and queued for approval in Slack.</p>
        </div>
        <span class="mode-badge mode-submitted">${sourceDetailModeLabels.submitted}</span>
      </div>

      <div class="submission-banner">
        ${icons.inbox}
        <div>
          <strong>Approval request created</strong>
          <p>${serviceName} / ${envName} / ${sourceLabel} is now waiting for review in Slack. The UI shows the created request and pending state.</p>
        </div>
      </div>

      <div class="submission-summary-grid">
        <article class="submission-summary">
          <span>Request</span>
          <strong>${escapeHtml(receipt.requestId)}</strong>
          <em>Status: pending · ${receipt.changeCount} change${receipt.changeCount === 1 ? '' : 's'} captured</em>
        </article>
        <article class="submission-summary">
          <span>Approval route</span>
          <strong>Workspace -> service -> env -> source</strong>
          <em>${escapeHtml(receipt.routeSummary)}</em>
        </article>
        <article class="submission-summary">
          <span>Next step</span>
          <strong>Pending in Slack</strong>
          <em>${escapeHtml(receipt.nextStepSummary)}</em>
        </article>
        <article class="submission-summary">
          <span>Slack thread</span>
          <strong>${escapeHtml(receipt.slackThreadTs)}</strong>
          <em>Thread anchor returned by the approval service.</em>
        </article>
      </div>

      ${renderApprovalPathContext(receipt)}

      <div class="action-row">
        <button data-source-action="return-view">Return to source</button>
        <button class="primary" data-source-action="open-request">Open Request</button>
      </div>
    </div>
  `;
};

const renderSourceDetailState = (type, source) => {
  const draft = getSourceDraft(type, source, state.selectedEnvName);
  if (state.sourceDetailMode === 'submitted') return renderSourceSubmittedState(type, source, draft);
  if (state.sourceDetailMode === 'edit') return renderSourceEditState(type, source, draft);
  if (state.sourceDetailMode === 'preview') return renderSourcePreviewState(type, source, draft);
  if (state.sourceDetailMode === 'history') return renderSourceHistoryState(type, source, draft, false);
  if (state.sourceDetailMode === 'restore') return renderSourceHistoryState(type, source, draft, true);
  return renderSourceViewState(type, source, draft);
};

const renderSourceDetail = (type, source) => renderSourceDetailState(type, source);

/* ── Source Selector Sidebar ── */

const renderSourceSelector = (environment, selectedSourceType) =>
  getSourceTypes(environment)
    .map((type) => {
      const source = environment.sources[type];
      const meta = sourceTypeMeta[type];
      return `
        <button class="source-selector ${type === selectedSourceType ? 'active' : ''}" data-source="${type}">
          <strong>${meta.title}</strong>
          <span>${getSourceSummary(type, source)}</span>
        </button>
      `;
    })
    .join('');

/* ── Env Workspace ── */

const renderEnvWorkspace = (environment, selectedSourceType) => {
  if (!environment) {
    return `
      <section class="empty-state compact">
        <div>
          <span class="eyebrow">Environment</span>
          <h2>Select an environment</h2>
          <p>Choose an environment from the board above.</p>
        </div>
      </section>
    `;
  }

  const selectedSource = environment.sources?.[selectedSourceType] ?? null;
  if (!selectedSource) {
    return `
      <section class="empty-state compact">
        <div>
          <span class="eyebrow">Source</span>
          <h2>No source selected</h2>
          <p>This environment has no source families in the current fixture.</p>
        </div>
      </section>
    `;
  }

  return `
    <section class="env-workspace">
      <header class="panel-header">
        <div>
          <span class="eyebrow">${environment.stageLabel} environment</span>
          <h2>${environment.name}</h2>
          <p>${getSourceTypes(environment).length} source families available.</p>
        </div>
      </header>
      <div class="env-workspace-layout">
        <aside class="source-sidebar">
          <div class="source-sidebar-header">
            <span class="eyebrow">Sources</span>
            <strong>Select a source</strong>
          </div>
          <div class="source-selector-list">
            ${renderSourceSelector(environment, selectedSourceType)}
          </div>
        </aside>
        ${renderSourceDetail(selectedSourceType, selectedSource)}
      </div>
    </section>
  `;
};

/* ── Service Detail ── */

const renderServiceDetail = (service, detail, errorMessage) => {
  if (!service) {
    return `
      <section class="empty-state">
        <div>
          ${icons.cube}
          <h2>Select a service</h2>
          <p>Choose a managed service from the list to inspect its environments and configuration sources.</p>
        </div>
      </section>
    `;
  }

  if (errorMessage) {
    return `
      <section class="detail-panel">
        <header class="detail-hero">
          <div>
            <span class="eyebrow">Service</span>
            <h2>${service.name}</h2>
            <p>Service detail fixture is unavailable.</p>
          </div>
          <div class="detail-badges">
            <span class="badge">${service.deploymentType}</span>
            <span class="badge">${service.owner}</span>
          </div>
        </header>
        <section class="summary-panel">
          <h2>Load error</h2>
          <p>${errorMessage}</p>
        </section>
      </section>
    `;
  }

  if (!detail) {
    return `
      <section class="empty-state">
        <div>
          ${icons.cube}
          <h2>${service.name}</h2>
          <p>Loading service details...</p>
        </div>
      </section>
    `;
  }

  const groups = getEnvironmentGroups(detail);
  const populated = groups.filter(({ environments }) => environments.length > 0);
  const environment = findEnvironmentRecord(detail, state.selectedEnvName);

  return `
    <section class="detail-panel">
      <header class="detail-hero">
        <div>
          <span class="eyebrow">Service</span>
          <h2>${detail.name}</h2>
        </div>
        <div class="detail-badges">
          <span class="badge">${detail.deploymentType}</span>
          <span class="badge">${detail.owner}</span>
        </div>
      </header>

      <section class="detail-grid">
        <article class="detail-stat"><span>Populated env groups</span><strong>${populated.length}</strong></article>
        <article class="detail-stat"><span>Environments</span><strong>${getAllEnvironments(detail).length}</strong></article>
        <article class="detail-stat"><span>Sources</span><strong>${environment ? getSourceTypes(environment).length : 0}</strong></article>
      </section>

      <section>
        <div class="panel-header">
          <div>
            <span class="eyebrow">Env board</span>
            <h2>Environments</h2>
            <p>Select an environment to open its source workspace.</p>
          </div>
        </div>
        <div class="env-board">
          ${renderEnvGroups(detail, state.selectedEnvName)}
        </div>
      </section>

      ${renderEnvWorkspace(environment, state.selectedSourceType)}
    </section>
  `;
};

/* ── Level 1: Service List (full-width) ── */

const renderServiceListPage = (services) => `
  <section class="page workspace">
    <header class="page-header">
      <div>
        <span class="eyebrow">Workspace</span>
        <h1>Managed Services</h1>
        <p>Select a service to view its environments and configuration sources.</p>
      </div>
      <span class="refresh-meta">${icons.refresh} ${services.items.length} services</span>
    </header>
    <div class="service-table">
      <div class="service-list-header">
        <span></span>
        <span>Service</span>
        <span>Owner</span>
        <span>Type</span>
        <span>Stages</span>
        <span>Envs</span>
        <span>Sources</span>
        <span></span>
      </div>
      <section class="service-list">
        ${services.items.map((s) => renderServiceCardLg(s)).join('')}
      </section>
    </div>
  </section>
`;

/* ── Level 2: Service > Environments ── */

const renderServiceEnvPage = (service, detail, errorMessage) => {
  if (errorMessage) {
    return `
      <section class="page workspace">
        ${renderBreadcrumb()}
        <section class="summary-panel">
          <h2>Service detail unavailable</h2>
          <p>${errorMessage}</p>
        </section>
      </section>
    `;
  }

  if (!detail) {
    return `
      <section class="page workspace">
        ${renderBreadcrumb()}
        <section class="empty-state compact">
          <div>
            ${icons.cube}
            <h2>${service.name}</h2>
            <p>Loading service details...</p>
          </div>
        </section>
      </section>
    `;
  }

  const groups = getEnvironmentGroups(detail);
  const populated = groups.filter(({ environments }) => environments.length > 0);
  const allEnvs = getAllEnvironments(detail);
  const sourceLabels = (env) => getSourceTypes(env).map((t) => sourceTypeMeta[t]?.label ?? t);

  return `
    <section class="page workspace">
      ${renderBreadcrumb()}

      <div class="scope-header">
        <div class="scope-header-info">
          <h2>${detail.name}</h2>
          <p>${detail.owner} · ${detail.deploymentType} · ${allEnvs.length} environment${allEnvs.length === 1 ? '' : 's'} across ${populated.length} stage${populated.length === 1 ? '' : 's'}</p>
        </div>
        <div class="detail-badges">
          <span class="badge">${detail.deploymentType}</span>
          <span class="badge">${detail.owner}</span>
        </div>
      </div>

      <section class="detail-grid">
        <article class="detail-stat"><span>Populated env groups</span><strong>${populated.length}</strong></article>
        <article class="detail-stat"><span>Environments</span><strong>${allEnvs.length}</strong></article>
        <article class="detail-stat"><span>Total sources</span><strong>${groups.reduce((t, g) => t + g.sourceCount, 0)}</strong></article>
      </section>

      ${envStageOrder.map((stage) => {
    const envs = detail.environments?.[stage] ?? [];
    if (envs.length === 0) return '';
    return `
          <section>
          <div class="panel-header">
              <div>
                <span class="eyebrow">${envStageLabels[stage]}</span>
                <h2>${envs.length} environment${envs.length === 1 ? '' : 's'}</h2>
              </div>
            </div>
            <div class="scope-env-grid">
              ${envs.map((env) => `
                <button class="env-card" data-env="${env.name}">
                  <div class="env-card-head">
                    <strong>${env.name}</strong>
                    <span class="badge">${envStageLabels[stage]}</span>
                  </div>
                  <div class="env-card-sources">
                    ${sourceLabels(env).map((l) => `<span class="badge subtle">${l}</span>`).join('')}
                  </div>
                  <span style="color:var(--muted);font-size:0.75rem">${countSources(env)} source type${countSources(env) === 1 ? '' : 's'}</span>
                </button>
              `).join('')}
            </div>
          </section>
        `;
  }).join('')}
    </section>
  `;
};

/* ── Level 3: Env Workspace (env selected) ── */

const renderScopeWorkspacePage = (detail, environment) => {
  const selectedSource = environment?.sources?.[state.selectedSourceType] ?? null;

  return `
    <section class="page workspace">
      ${renderBreadcrumb()}

      <div class="scope-header">
        <div class="scope-header-info">
          <h2>${detail.name} / ${environment.name}</h2>
          <p>${environment.stageLabel} environment · ${getSourceTypes(environment).length} source families</p>
        </div>
        <div class="scope-header-actions">
          <button class="back-button" data-nav="breadcrumb-service">${icons.arrowLeft} Back to environments</button>
        </div>
      </div>

      <div class="env-workspace-layout">
        <aside class="source-sidebar">
          <div class="source-sidebar-header">
            <span class="eyebrow">Sources</span>
            <strong>Select a source</strong>
          </div>
          <div class="source-selector-list">
            ${renderSourceSelector(environment, state.selectedSourceType)}
          </div>
        </aside>
        ${selectedSource
      ? renderSourceDetail(state.selectedSourceType, selectedSource)
      : `<section class="empty-state compact"><div><span class="eyebrow">Source</span><h2>No source selected</h2><p>Select a source from the sidebar.</p></div></section>`
    }
      </div>
    </section>
  `;
};

/* ── Workspace Page (router) ── */

const renderWorkspace = (services, selectedServiceName, selectedServiceDetail, selectedServiceError) => {
  if (!selectedServiceName) {
    return renderServiceListPage(services);
  }

  const service = getSelectedServiceRecord();
  if (!service) {
    return renderServiceListPage(services);
  }

  if (!state.selectedEnvName) {
    return renderServiceEnvPage(service, selectedServiceDetail, selectedServiceError);
  }

  if (selectedServiceDetail) {
    const environment = findEnvironmentRecord(selectedServiceDetail, state.selectedEnvName);
    if (environment) {
      return renderScopeWorkspacePage(selectedServiceDetail, environment);
    }
  }

  return renderServiceEnvPage(service, selectedServiceDetail, selectedServiceError);
};

/* ── Requests Page ── */

const fmtDate = (iso) => {
  const d = new Date(iso);
  return d.toLocaleDateString('en-GB', { day: '2-digit', month: 'short', year: 'numeric' }) +
    ' ' + d.toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' });
};

const REQUEST_STATUS_LABELS = { pending: 'Pending', approved: 'Approved', rejected: 'Rejected' };
const DRIFT_SEVERITY_LABELS = { high: 'High', medium: 'Medium', low: 'Low' };
const ACCESS_ACTION_LABELS = { reveal: 'Reveal', rotate: 'Rotate', check: 'Check' };

const renderRequestChanges = (req) => {
  if (req.sourceType === 'secretVariables') {
    return renderKvReviewTable(req.changes, (label) => (req.secretNames ?? {})[label] ?? '');
  }
  if (req.sourceType === 'envVariables') {
    return renderKvReviewTable(req.changes);
  }
  if (req.sourceType === 'helmSections') {
    return `
      <div class="helm-sections-list">
        <div class="helm-section-block">
          <div class="helm-section-label">
            <strong>${escapeHtml(req.sectionName ?? '')}</strong>
            <span class="badge warn">${req.changes.length} change${req.changes.length === 1 ? '' : 's'}</span>
          </div>
          ${renderKvDiffInline(req.changes)}
        </div>
      </div>
    `;
  }
  return renderKvDiffInline(req.changes);
};

const renderRequestDetail = (req) => {
  const statusClass = req.status === 'approved' ? 'success' : req.status === 'rejected' ? 'danger' : 'warn';
  const sourceLabel = sourceTypeMeta[req.sourceType]?.title ?? req.sourceType;
  const isSlackApprovalRequest = Boolean(req.workflowId && req.workflowType && req.slackChannelId && req.slackThreadTs);
  return `
    <div class="page-container">
      <div class="page-breadcrumb">
        <button class="breadcrumb-link" data-nav="requests-list">${icons.arrowLeft} Requests</button>
        <span>/</span>
        <span>${escapeHtml(req.id)}</span>
      </div>
      <div class="req-detail-header">
        <div class="req-detail-meta">
          <h2>${escapeHtml(req.id)}</h2>
          <div class="req-detail-tags">
            <span class="badge subtle">${escapeHtml(req.service)} / ${escapeHtml(req.env)}</span>
            <span class="badge subtle">${escapeHtml(sourceLabel)}</span>
            <span class="badge ${statusClass}">${REQUEST_STATUS_LABELS[req.status]}</span>
          </div>
          <p class="req-meta-line">Submitted by <strong>${escapeHtml(req.submitter)}</strong> · ${fmtDate(req.submittedAt)}</p>
          ${isSlackApprovalRequest ? `
            <p class="req-meta-line">Pending in Slack · request <strong>${escapeHtml(req.requestId ?? req.id)}</strong> · thread <strong>${escapeHtml(req.slackThreadTs)}</strong></p>
          ` : ''}
          ${isSlackApprovalRequest ? `
            <div class="approval-context" style="margin-top:0.875rem">
              <div class="approval-context-head">
                <div>
                  <span class="eyebrow">Approval handoff</span>
                  <h4>Slack-owned request metadata</h4>
                  <p>This request is created by the third-party approval service. Review happens in Slack, not in-app.</p>
                </div>
                <span class="badge subtle">pending</span>
              </div>
              <div class="approval-context-grid">
                <article>
                  <span>request_id</span>
                  <strong>${escapeHtml(req.requestId ?? req.id)}</strong>
                </article>
                <article>
                  <span>workflow_id</span>
                  <strong>${escapeHtml(req.workflowId)}</strong>
                </article>
                <article>
                  <span>workflow_type</span>
                  <strong>${escapeHtml(req.workflowType)}</strong>
                </article>
                <article>
                  <span>slack_channel_id</span>
                  <strong>${escapeHtml(req.slackChannelId)}</strong>
                </article>
                <article>
                  <span>slack_thread_ts</span>
                  <strong>${escapeHtml(req.slackThreadTs)}</strong>
                </article>
                <article>
                  <span>status</span>
                  <strong>pending</strong>
                </article>
              </div>
            </div>
          ` : ''}
          ${req.approvedBy ? `<p class="req-meta-line">Approved by <strong>${escapeHtml(req.approvedBy)}</strong> · ${fmtDate(req.approvedAt)}</p>` : ''}
          ${req.rejectedBy ? `<p class="req-meta-line req-rejected">Rejected by <strong>${escapeHtml(req.rejectedBy)}</strong> · ${fmtDate(req.rejectedAt)}</p>` : ''}
          ${req.rejectionReason ? `<p class="req-rejection-reason">${escapeHtml(req.rejectionReason)}</p>` : ''}
        </div>
        ${req.status === 'pending' && !isSlackApprovalRequest ? `
          <div class="req-detail-actions">
            <button class="danger-btn">Reject</button>
            <button class="primary">Approve</button>
          </div>
        ` : ''}
      </div>
      <div class="req-changes-section">
        <h3>Changes</h3>
        ${req.type === 'restore' && req.restoreNote ? `
          <div class="restore-banner" style="margin-bottom:0.875rem">
            ${icons.shield}
            <div>
              <strong>Rollback request</strong>
              <p>${escapeHtml(req.restoreNote)}</p>
            </div>
          </div>
        ` : ''}
        ${renderRequestChanges(req)}
      </div>
    </div>
  `;
};

const renderRequestsList = () => {
  const pending = MOCK_REQUESTS.filter(r => r.status === 'pending');
  const history = MOCK_REQUESTS.filter(r => r.status !== 'pending');
  const renderRow = (req) => {
    const statusClass = req.status === 'approved' ? 'success' : req.status === 'rejected' ? 'danger' : 'warn';
    const sourceLabel = sourceTypeMeta[req.sourceType]?.label ?? req.sourceType;
    return `
      <div class="req-row" data-request-id="${escapeHtml(req.id)}">
        <span class="req-id">${escapeHtml(req.id)}</span>
        <span class="req-target">${escapeHtml(req.service)}<em>/${escapeHtml(req.env)}</em></span>
        <span class="req-source">${escapeHtml(sourceLabel)}${req.type === 'restore' ? ' <span class="badge warn" style="font-size:0.625rem;padding:0.1rem 0.35rem;vertical-align:middle">Rollback</span>' : ''}</span>
        <span class="req-changes">${req.changes.length} change${req.changes.length === 1 ? '' : 's'}</span>
        <span class="req-submitter">${escapeHtml(req.submitter.split('@')[0])}</span>
        <span class="req-date">${fmtDate(req.submittedAt)}</span>
        <span class="badge ${statusClass} req-status">${REQUEST_STATUS_LABELS[req.status]}</span>
        <span class="req-arrow">${icons.arrowLeft}</span>
      </div>
    `;
  };
  return `
    <div class="page-container">
      <div class="page-header">
        <h1>Requests</h1>
        <p>${pending.length} pending approval</p>
      </div>
      <section class="req-section">
        <h2>Pending <span class="badge warn">${pending.length}</span></h2>
        <div class="req-table">
          <div class="req-header">
            <span>ID</span><span>Target</span><span>Source</span><span>Changes</span>
            <span>Submitter</span><span>Date</span><span>Status</span><span></span>
          </div>
          ${pending.map(renderRow).join('')}
        </div>
      </section>
      ${history.length > 0 ? `
        <section class="req-section">
          <h2>History</h2>
          <div class="req-table">
            <div class="req-header">
              <span>ID</span><span>Target</span><span>Source</span><span>Changes</span>
              <span>Submitter</span><span>Date</span><span>Status</span><span></span>
            </div>
            ${history.map(renderRow).join('')}
          </div>
        </section>
      ` : ''}
    </div>
  `;
};

const renderRequests = () => {
  if (state.selectedRequestId) {
    const req = MOCK_REQUESTS.find(r => r.id === state.selectedRequestId);
    return req ? renderRequestDetail(req) : renderRequestsList();
  }
  return renderRequestsList();
};

/* ── Drift Page ── */

const renderDrift = () => `
  <div class="page-container">
    <div class="page-header">
      <h1>Drift</h1>
      <p>${MOCK_DRIFT.length} open drift scope${MOCK_DRIFT.length === 1 ? '' : 's'} need reconciliation</p>
    </div>
    <div class="req-table">
      <div class="req-header drift-header">
        <span>ID</span><span>Target</span><span>Source</span>
        <span>Class</span><span>Severity</span><span>Detected</span>
      </div>
      ${MOCK_DRIFT.map((d) => `
        <div class="req-row drift-row">
          <span class="req-id">${escapeHtml(d.id)}</span>
          <span class="req-target">${escapeHtml(d.service)}<em>/${escapeHtml(d.env)}</em></span>
          <span class="req-source">${escapeHtml(sourceTypeMeta[d.sourceType]?.label ?? d.sourceType)}</span>
          <span class="drift-class">${escapeHtml(d.driftClass)}</span>
          <span class="badge ${d.severity === 'high' ? 'danger' : d.severity === 'medium' ? 'warn' : 'subtle'}">${DRIFT_SEVERITY_LABELS[d.severity]}</span>
          <span class="req-date">${fmtDate(d.detectedAt)}</span>
        </div>
        <div class="drift-detail-row">
          <span></span>
          <div class="drift-detail-body">
            <p>${escapeHtml(d.description)}</p>
            ${renderKvDiff(d.driftedKeys.map(k => ({ kind: 'update', label: k.key, from: k.expected, to: k.actual })))}
          </div>
        </div>
      `).join('')}
    </div>
  </div>
`;

/* ── Access Page ── */

const renderAccess = () => `
  <div class="page-container">
    <div class="page-header">
      <h1>Access</h1>
      <p>Recent secret reveal and rotation activity</p>
    </div>
    <div class="req-table">
      <div class="req-header access-header">
        <span>ID</span><span>User</span><span>Target</span><span>Source</span>
        <span>Action</span><span>Keys</span><span>Time</span>
      </div>
      ${MOCK_ACCESS.map((a) => `
        <div class="req-row access-row">
          <span class="req-id">${escapeHtml(a.id)}</span>
          <span class="req-submitter">${escapeHtml(a.user)}</span>
          <span class="req-target">${escapeHtml(a.service)}<em>/${escapeHtml(a.env)}</em></span>
          <span class="req-source">${escapeHtml(sourceTypeMeta[a.sourceType]?.label ?? a.sourceType)}</span>
          <span class="badge ${a.action === 'rotate' ? 'warn' : 'subtle'}">${ACCESS_ACTION_LABELS[a.action]}</span>
          <span class="access-keys">${a.keys.map(k => `<code>${escapeHtml(k)}</code>`).join(' ')}</span>
          <span class="req-date">${fmtDate(a.accessedAt)}</span>
        </div>
        <div class="access-reason-row">
          <span></span><span></span>
          <span class="access-reason">${escapeHtml(a.reason)}</span>
        </div>
      `).join('')}
    </div>
  </div>
`;

/* ── Users Page ── */

const renderUsers = () => {
  const roleOrder = ['tl', 'sre', 'qa', 'dev'];
  const roleCounts = roleOrder.map(r => ({ role: r, count: MOCK_USERS.filter(u => u.role === r).length }));

  const getInitials = (name) => name.split(' ').map(p => p[0]).join('').slice(0, 2).toUpperCase();

  const fmtLastActive = (iso) => {
    const diff = Date.now() - new Date(iso).getTime();
    const mins = Math.floor(diff / 60000);
    if (mins < 60) return `${mins}m ago`;
    const hrs = Math.floor(mins / 60);
    if (hrs < 24) return `${hrs}h ago`;
    const days = Math.floor(hrs / 24);
    return `${days}d ago`;
  };

  const renderUserRow = (u) => {
    const meta = ROLE_META[u.role] ?? ROLE_META.dev;
    const initials = getInitials(u.name);
    const isInactive = u.status === 'inactive';
    return `
      <div class="user-row${isInactive ? ' user-inactive' : ''}">
        <div class="user-cell-identity">
          <div class="user-avatar" data-role="${u.role}">${initials}</div>
          <div class="user-identity-info">
            <strong>${escapeHtml(u.name)}</strong>
            <span>${escapeHtml(u.email)}</span>
          </div>
        </div>
        <div class="user-cell-role">
          <span class="badge ${meta.badgeClass} user-role-badge">${meta.label}</span>
          <span class="user-role-desc">${meta.desc}</span>
        </div>
        <span class="user-cell-team">
          <span class="badge subtle">${escapeHtml(u.team)}</span>
        </span>
        <span class="user-cell-status">
          <span class="user-status-dot ${isInactive ? 'inactive' : 'active'}"></span>
          <span>${isInactive ? 'Inactive' : 'Active'}</span>
        </span>
        <span class="user-cell-last">${fmtLastActive(u.lastActive)}</span>
        <div class="user-cell-actions">
          <button class="ghost-button user-action-btn">Edit role</button>
        </div>
      </div>
    `;
  };

  const grouped = roleOrder.map(role => ({
    role,
    users: MOCK_USERS.filter(u => u.role === role)
  })).filter(g => g.users.length > 0);

  return `
    <div class="page-container">
      <div class="page-header">
        <div>
          <h1>Users</h1>
          <p>${MOCK_USERS.filter(u => u.status === 'active').length} active · ${MOCK_USERS.length} total</p>
        </div>
        <button class="primary" style="align-self:flex-start">+ Invite User</button>
      </div>

      <div class="role-stat-row">
        ${roleCounts.map(({ role, count }) => {
    const meta = ROLE_META[role];
    return `
          <div class="role-stat-card">
            <div class="role-stat-top">
              <span class="badge ${meta.badgeClass} user-role-badge">${meta.label}</span>
              <strong>${count}</strong>
            </div>
            <span class="role-stat-desc">${meta.desc}</span>
          </div>
        `;
  }).join('')}
      </div>

      ${grouped.map(({ role, users }) => {
    const meta = ROLE_META[role];
    return `
        <section class="req-section">
          <h2>
            <span class="badge ${meta.badgeClass} user-role-badge">${meta.label}</span>
            ${meta.desc}
            <span class="user-section-count">${users.length}</span>
          </h2>
          <div class="user-table">
            <div class="user-header">
              <span>User</span>
              <span>Role</span>
              <span>Team</span>
              <span>Status</span>
              <span>Last active</span>
              <span></span>
            </div>
            ${users.map(renderUserRow).join('')}
          </div>
        </section>
      `;
  }).join('')}

      <section class="role-permissions-section">
        <h2>Role Permissions</h2>
        <div class="role-permissions-grid">
          ${roleOrder.map(role => {
    const meta = ROLE_META[role];
    return `
            <div class="role-permission-card">
              <div class="role-permission-head">
                <span class="badge ${meta.badgeClass} user-role-badge">${meta.label}</span>
                <strong>${meta.desc}</strong>
              </div>
              <ul class="role-permission-list">
                ${meta.permissions.map(p => `<li>${escapeHtml(p)}</li>`).join('')}
              </ul>
            </div>
          `;
  }).join('')}
        </div>
      </section>
    </div>
  `;
};



const renderPlaceholder = (view) => `
  <section class="empty-state">
    <div>
      ${icons.cog}
      <h2>${view[0].toUpperCase()}${view.slice(1)}</h2>
      <p>This page is part of the navigation shell. Implementation is focused on Overview and Workspace.</p>
    </div>
  </section>
`;

/* ── Content Router ── */

const renderContent = () => {
  if (state.activeView === 'overview') return renderOverview(state.overview);
  if (state.activeView === 'workspace') {
    return renderWorkspace(
      state.services,
      state.selectedServiceName,
      state.serviceDetails.get(state.selectedServiceName) ?? null,
      state.serviceDetailErrors.get(state.selectedServiceName) ?? null
    );
  }
  if (state.activeView === 'requests') return renderRequests();
  if (state.activeView === 'drift') return renderDrift();
  if (state.activeView === 'access') return renderAccess();
  if (state.activeView === 'users') return renderUsers();
  return renderPlaceholder(state.activeView);
};

/* ── Render + Event Binding ── */

const renderApp = () => {
  app.innerHTML = `
    <main class="app-shell">
      ${renderSidebar(state.activeView)}
      <section class="app-main">
        <div class="content-frame">${renderContent()}</div>
      </section>
    </main>
  `;

  app.querySelectorAll('[data-view]').forEach((btn) => {
    btn.addEventListener('click', () => navigateTo(btn.dataset.view));
  });

  app.querySelectorAll('[data-service]').forEach((btn) => {
    btn.addEventListener('click', () => navigateTo('workspace', btn.dataset.service));
  });

  app.querySelectorAll('[data-env]').forEach((btn) => {
    btn.addEventListener('click', () => navigateTo('workspace', state.selectedServiceName, btn.dataset.env));
  });

  app.querySelectorAll('[data-nav]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const action = btn.dataset.nav;
      if (action === 'breadcrumb-services') {
        navigateTo('workspace');
      } else if (action === 'breadcrumb-service') {
        navigateTo('workspace', state.selectedServiceName);
      } else if (action === 'requests-list') {
        state.selectedRequestId = null;
        pushRoute();
        renderApp();
      }
    });
  });

  app.querySelectorAll('[data-request-id]').forEach((row) => {
    row.addEventListener('click', () => {
      state.selectedRequestId = row.dataset.requestId;
      pushRoute();
      renderApp();
    });
  });

  app.querySelectorAll('[data-source]').forEach((btn) => {
    btn.addEventListener('click', () => {
      state.selectedSourceType = btn.dataset.source;
      state.sourceDetailMode = 'view';
      replaceRoute();
      renderApp();
    });
  });

  app.querySelectorAll('[data-source-action]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const action = btn.dataset.sourceAction;
      const selectedDetail = state.serviceDetails.get(state.selectedServiceName);
      const selectedEnv = findEnvironmentRecord(selectedDetail, state.selectedEnvName);
      const selectedSource = selectedEnv?.sources?.[state.selectedSourceType];
      const currentDraft = selectedSource ? getSourceDraft(state.selectedSourceType, selectedSource, state.selectedEnvName) : null;

      if (action === 'manage') state.sourceDetailMode = 'edit';
      else if (action === 'review') state.sourceDetailMode = 'preview';
      else if (action === 'back') state.sourceDetailMode = 'edit';
      else if (action === 'return-view') state.sourceDetailMode = 'view';
      else if (action === 'open-request') {
        if (state.sourceSubmission?.requestId) {
          state.selectedRequestId = state.sourceSubmission.requestId;
        }
        state.activeView = 'requests';
        pushRoute();
        renderApp();
        return;
      }
      else if (action === 'history') {
        state.sourceDetailMode = 'history';
        state.expandedHistoryId = null;
      }
      else if (action === 'source-restore') {
        state.sourceDetailMode = 'restore';
        state.expandedHistoryId = null;
      }
      else if (action === 'add-row' && currentDraft) {
        addDraftRow(currentDraft, state.selectedSourceType);
        syncSourceDraft(state.selectedSourceType, currentDraft);
      } else if (action === 'delete-row' && currentDraft) {
        deleteDraftRow(currentDraft, btn.dataset.rowId);
        syncSourceDraft(state.selectedSourceType, currentDraft);
      } else if (action === 'submit' && currentDraft) {
        const receipt = buildSubmissionReceipt(state.selectedSourceType, currentDraft);
        state.sourceSubmission = receipt;
        MOCK_REQUESTS.unshift({
          id: receipt.requestId,
          service: receipt.serviceName,
          env: receipt.envName,
          sourceType: receipt.sourceType,
          submitter: 'grace.yu@wati.io',
          submittedAt: receipt.submittedAt,
          status: 'pending',
          requestTitle: receipt.title,
          requestSummary: receipt.details.summary,
          workflowId: receipt.workflowId,
          workflowType: receipt.workflowType,
          slackChannelId: receipt.slackChannelId,
          slackThreadTs: receipt.slackThreadTs,
          changes: cloneData(receipt.changes),
          ...(receipt.sourceType === 'helmSections' ? { sectionName: currentDraft.sectionName } : {}),
          ...(receipt.sourceType === 'secretVariables'
            ? {
                secretNames: Object.fromEntries((currentDraft.sourceRows ?? []).map((row) => [row.name ?? row.key, row.generatedSecretName ?? row.secret ?? '']))
              }
            : {})
        });
        state.sourceDetailMode = 'submitted';
      } else if (action === 'cancel') {
        if (state.selectedSourceType) discardSourceDraft(state.selectedSourceType);
        state.sourceDetailMode = 'view';
      } else {
        state.sourceDetailMode = 'view';
      }

      renderApp();
    });
  });

  app.querySelectorAll('[data-history-toggle]').forEach((btn) => {
    btn.addEventListener('click', (e) => {
      e.stopPropagation();
      const id = btn.dataset.historyToggle;
      state.expandedHistoryId = state.expandedHistoryId === id ? null : id;
      renderApp();
    });
  });

  app.querySelectorAll('[data-history-restore]').forEach((btn) => {
    btn.addEventListener('click', (e) => {
      e.stopPropagation();
      const histId = btn.dataset.historyRestore;
      const entry = MOCK_SOURCE_HISTORY.find(h => h.id === histId);
      if (!entry) return;
      const newId = `REQ-0${50 + Math.floor(Math.random() * 10)}`;
      MOCK_REQUESTS.unshift({
        id: newId,
        service: state.selectedServiceName ?? 'whatsapp_inbox',
        env: state.selectedEnvName ?? 'mt-dev',
        sourceType: state.selectedSourceType ?? 'envVariables',
        type: 'restore',
        submitter: 'grace.yu@wati.io',
        submittedAt: new Date().toISOString(),
        status: 'pending',
        restoreNote: `Restore to state before ${entry.summary} (${entry.id})`,
        restoreHistoryRef: entry.id,
        changes: entry.changes
      });
      state.sourceDetailMode = 'view';
      state.expandedHistoryId = null;
      navigateTo('requests');
    });
  });
};

/* ── Inline Input Handling ── */

app.addEventListener('input', (event) => {
  const target = event.target;
  if (!(target instanceof HTMLInputElement || target instanceof HTMLTextAreaElement) || !target.dataset.draftType) return;

  const draftType = target.dataset.draftType;
  const selectedDetail = state.serviceDetails.get(state.selectedServiceName);
  const selectedEnv = findEnvironmentRecord(selectedDetail, state.selectedEnvName);
  const selectedSource = selectedEnv?.sources?.[draftType];
  if (!selectedSource) return;

  const draft = getSourceDraft(draftType, selectedSource, state.selectedEnvName);
  const rowId = target.dataset.draftRow;
  const field = target.dataset.draftField;

  if (draftType === 'nfsFile' && field === 'content') {
    updateNfsDraftContent(draft, target.value);
    syncSourceDraft(draftType, draft);
    return;
  }

  if (draftType === 'helmSections' && field === 'helm-yaml') {
    const sectionName = target.dataset.draftSection;
    if (!sectionName) return;
    draft.helmYamlMap?.set(sectionName, target.value);
    draft.sectionName = sectionName;
    const lines = target.value.split('\n').filter((l) => l.trim() && !l.trim().startsWith('#'));
    const parsed = lines.map((line) => {
      const sep = line.indexOf(':');
      if (sep < 0) return null;
      const k = line.slice(0, sep).trim();
      let v = line.slice(sep + 1).trim();
      try { v = JSON.parse(v); } catch { /* keep as string */ }
      return k ? { key: k, value: String(v) } : null;
    }).filter(Boolean);
    draft.rows = parsed.map(({ key, value }, i) => ({ id: `helm-${i}`, key, value, deleted: false }));
    draft.nextRowId = draft.rows.length;
    const origData = draft.helmOriginalData?.get(sectionName) ?? {};
    draft.sourceRows = Object.entries(origData).map(([key, value]) => ({ key, value: String(value) }));
    syncSourceDraft(draftType, draft);
    return;
  }

  if (!rowId || !field) return;
  const row = draft.rows?.find((r) => r.id === rowId);
  if (!row) return;

  if (draftType === 'secretVariables' && field === 'name') {
    row.name = target.value;
    row.generatedSecretName = `${state.selectedEnvName ?? 'env'}-${target.value.toLowerCase()}-latest`;
  } else if (field === 'key') {
    row.key = target.value;
  } else if (field === 'value' || field === 'currentValue') {
    row.value = target.value;
    if (draftType === 'secretVariables') row.currentValue = target.value;
  }

  syncSourceDraft(draftType, draft);
});

/* ── Init ── */

const init = async () => {
  state.overview = await loadJson('overview.json');
  state.services = await loadJson('services.json');

  for (const svc of state.services.items) {
    await ensureServiceDetail(svc.name);
  }

  const parsed = parseHash();
  state.activeView = parsed.activeView;
  state.selectedServiceName = parsed.selectedServiceName;
  state.selectedEnvName = parsed.selectedEnvName;
  state.sourceDetailMode = 'view';

  if (parsed.selectedServiceName) {
    const detail = await ensureServiceDetail(parsed.selectedServiceName);
    if (parsed.selectedEnvName) {
      syncWorkspaceSelection(detail);
    }
  }

  replaceRoute();
  renderApp();
};

init().catch((error) => {
  app.innerHTML = `
    <main class="app-shell">
      ${renderSidebar(state.activeView)}
      <section class="app-main">
        <section class="empty-state">
          <div>
            <span class="eyebrow">Error</span>
            <h2>Data unavailable</h2>
            <p>${error.message}</p>
          </div>
        </section>
      </section>
    </main>
  `;
});
