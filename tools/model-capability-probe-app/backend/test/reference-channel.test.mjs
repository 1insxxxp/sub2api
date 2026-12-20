import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import vm from 'node:vm';
const sandbox = vm.createContext({ Date });
for (const name of ['channel-reference.js', 'channel-runner.js']) vm.runInContext(await fs.readFile(new URL('../../frontend/' + name, import.meta.url), 'utf8'), sandbox);
const api = sandbox.GeminiReference;
const plain = value => JSON.parse(JSON.stringify(value));
const fixtures = JSON.parse(await fs.readFile(new URL('./fixtures/gemilens-workflows.json', import.meta.url)));
for (const fixture of fixtures) test('GemiLens recorded reference · ' + fixture.name, async () => {
  let index = 0;
  const result = await api.run({ ...fixture.options, send: async request => {
    const exchange = fixture.exchanges[index++];
    assert.ok(exchange, 'unexpected request ' + request.id);
    assert.deepEqual(plain(request), { id: exchange.id, protocol: exchange.protocol, body: exchange.body });
    return exchange.response;
  } });
  assert.equal(index, fixture.exchanges.length);
  const actual = plain(result);
  for (const [key, value] of Object.entries(fixture.expected.verdict)) assert.deepEqual((key === 'identityState' ? actual.verdict.modelIdentity?.state : actual.verdict[key]), value, 'verdict.' + key);
  // Human-readable diagnostic prose belongs to this application. All decision inputs must agree.
  for (const [key, value] of Object.entries(fixture.expected.state)) if (!['poolInconsistencyNote', 'nonGeminiBackendReason'].includes(key)) assert.deepEqual(actual.state[key], value, 'state.' + key);
});
test('channel cancellation prevents the next request', async () => {
  const controller = new AbortController(); let calls = 0;
  await assert.rejects(api.run({ model:'gemini-4-carbon',signal:controller.signal,send:async () => { calls++; controller.abort(new Error('cancelled')); return {}; } }), /cancelled/);
  assert.equal(calls,1);
});
const verdicts = JSON.parse(await fs.readFile(new URL('./fixtures/gemilens-verdicts.json', import.meta.url)));
test('recorded classifier decisions cover packet, routing and safety combinations', () => {
  for (const [index, fixture] of verdicts.entries()) {
    const actual = plain(api.classify(fixture.state));
    for (const [key, value] of Object.entries(fixture.expected)) assert.deepEqual(actual[key], value, `case ${index} ${key}`);
  }
});

const parsers = JSON.parse(await fs.readFile(new URL('./fixtures/gemilens-parsers.json', import.meta.url)));
test('native and compatible response fields match recorded reference parsing', () => {
  for (const [index, fixture] of parsers.entries()) {
    const actual = plain(fixture.protocol === 'gemini' ? api.parseNative(fixture.json,fixture.rawText) : api.parseOpenAI(fixture.json,fixture.rawText));
    for (const [key,value] of Object.entries(fixture.expected)) assert.deepEqual(actual[key],value,`parser ${index} ${key}`);
  }
});

const packetVerdicts = JSON.parse(await fs.readFile(new URL('./fixtures/gemilens-packet-verdicts.json', import.meta.url)));
test('mixed pools and behavioral anomaly packet tags match recorded reference decisions', () => {
  const keys = ['grade', 'channelType', 'filterTier', 'activationMode', 'isTrueVertex', 'isTrueBlockNone',
    'modelSpoofDetected', 'channelRiskCode', 'isMixedPoolAdulterated', 'anomalousPacketTags', 'suspectedMixedPoolRetestHint'];
  for (const [index, fixture] of packetVerdicts.entries()) {
    const actual = plain(api.classify(fixture.state));
    for (const key of keys) assert.deepEqual(actual[key], fixture.expected[key], `packet case ${index} ${key}`);
  }
});
