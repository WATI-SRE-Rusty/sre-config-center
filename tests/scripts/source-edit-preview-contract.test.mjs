import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';

const js = fs.readFileSync('docs/prototypes/config-center-ui/app.js', 'utf8');

test('source detail keeps a mutable draft store and input wiring', () => {
  assert.match(js, /sourceDrafts:\s*new Map\(\)/);
  assert.match(js, /const getSourceDraft/);
  assert.match(js, /const syncSourceDraft/);
  assert.match(js, /const setDraftRowField/);
  assert.match(js, /const addDraftRow/);
  assert.match(js, /const deleteDraftRow/);
  assert.match(js, /const updateNfsDraftContent/);
  assert.match(js, /data-draft-type="\$\{type\}"/);
  assert.match(js, /data-draft-row="\$\{row\.id\}"/);
  assert.match(js, /data-draft-field="\$\{type === 'secretVariables' \? 'currentValue' : 'value'\}"/);
  assert.match(js, /data-source-action="add-row"/);
  assert.match(js, /data-source-action="delete-row"/);
});

test('source detail keeps approved manage labels in view state', () => {
  assert.match(js, /const sourceDetailActionLabels/);
  assert.match(js, /Manage Env Variables/);
  assert.match(js, /Manage Secret Variables/);
  assert.match(js, /Manage Config Section/);
  assert.match(js, /Manage Secret Values/);
  assert.match(js, /Manage Config File/);
  assert.match(js, /draft\.manageLabel/);
  assert.doesNotMatch(js, /draft\.editLabel/);
});

test('source detail preview construction uses current draft data', () => {
  const syncBlock = js.slice(js.indexOf('const syncSourceDraft'), js.indexOf('const renderDraftRows'));
  const previewBlock = js.slice(js.indexOf('const renderSourcePreviewState'), js.indexOf('const renderSourceDetailState'));
  const submitBlock = js.slice(js.indexOf("else if (action === 'submit' && currentDraft)"), js.indexOf("} else if (action === 'cancel')"));
  const requestDetailBlock = js.slice(js.indexOf('const renderRequestDetail'), js.indexOf('const renderRequestsList'));

  assert.match(js, /if \(type === 'envVariables' \|\| type === 'kubernetesSecret'\) \{/);
  assert.match(js, /if \(type === 'envVariables'\) \{\s*const values = source\.editModel \?\? source\.values \?\? \{\};/s);
  assert.match(js, /if \(type === 'kubernetesSecret'\) \{\s*const values = source\.editModel \?\? source\.values \?\? \{\};/s);
  assert.match(syncBlock, /draft\.editModel = Object\.fromEntries\(\s*activeRows\.map\(\(row\) => \[row\.key, row\.value\]\)\s*\)/s);
  assert.match(js, /draft\.changes = buildSourceChanges/);
  assert.match(js, /if \(type === 'helmSections'\) \{/);
  assert.match(syncBlock, /draft\.editModel = \{\s*name: draft\.sectionName \?\? draft\.title,\s*data: Object\.fromEntries\(activeRows\.map\(\(row\) => \[row\.key, row\.value\]\)\)\s*\}/s);
  assert.match(previewBlock, /if \(type === 'helmSections'\) \{[\s\S]*?buildAllHelmChanges\(draft\)[\s\S]*?changedSectionsHtml[\s\S]*?\}/s);
  assert.match(previewBlock, /if \(type === 'kubernetesSecret'\) \{[\s\S]*?renderSourcePreview\(type, \{ editModel: draft\.editModel \}\)[\s\S]*?\}/s);
  assert.match(previewBlock, /renderSourcePreview\(type, \{ editModel: draft\.editModel \}\)/);
  assert.doesNotMatch(previewBlock, /renderSourcePreview\(type, \{ values: draft\.editModel \}\)/);
  assert.match(previewBlock, /renderSourcePreview\(type, \{ content: draft\.editModel \}\)/);
  assert.match(js, /getActiveDraftRows/);
  assert.match(js, /Review Changes/);
  assert.match(js, /Back to Edit/);
  assert.match(js, /Submit for Approval/);
  assert.match(js, /const renderApprovalPathContext/);
  assert.match(js, /workflow_id/);
  assert.match(js, /workflow_type/);
  assert.match(js, /slack_channel_id/);
  assert.match(js, /details\.summary/);
  assert.match(previewBlock, /renderApprovalPathContext\(receiptPreview\)/);
  assert.match(js, /const renderSourceSubmittedState/);
  assert.match(js, /status: 'pending'/);
  assert.match(js, /slackChannelId: 'C01234567'/);
  assert.match(js, /state\.sourceDetailMode = 'submitted'/);
  assert.match(js, /mode-submitted/);
  assert.match(js, /Approval request created/);
  assert.match(js, /queued for approval in Slack/);
  assert.match(js, /Pending in Slack/);
  assert.match(js, /slackThreadTs/);
  assert.match(js, /Return to source/);
  assert.match(js, /Open Request/);
  assert.match(submitBlock, /state\.sourceDetailMode = 'submitted'/);
  assert.doesNotMatch(submitBlock, /state\.sourceDetailMode = 'view'/);
  assert.match(js, /isSlackApprovalRequest/);
  assert.match(js, /req\.status === 'pending' && !isSlackApprovalRequest/);
  assert.match(js, /request_id/);
  assert.match(js, /slack_thread_ts/);
  assert.match(requestDetailBlock, /Slack-owned request metadata/);
  assert.match(requestDetailBlock, /request_id/);
  assert.match(requestDetailBlock, /slack_channel_id/);
  assert.match(requestDetailBlock, /slack_thread_ts/);
  assert.match(requestDetailBlock, /req\.status === 'pending' && !isSlackApprovalRequest/);
});

test('helm and secret preview wording stay on the approved semantics', () => {
  assert.match(js, /getHelmSelectedSection/);
  assert.doesNotMatch(js, /slice\(0, 4\)/);
  assert.doesNotMatch(js, /secret binding/);
  assert.match(js, /secret-variable semantics/);
  assert.match(js, /generated secret names/);
});
