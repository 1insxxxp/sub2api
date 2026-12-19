const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');
const script = fs.readFileSync(path.join(__dirname, '../frontend/app.js'), 'utf8');
function connection(fetch) {
  const sandbox = { fetch, URL, Headers, AbortController, setTimeout, clearTimeout };
  vm.createContext(sandbox);
  const error = script.slice(script.indexOf('class ProbeError'), script.indexOf('function busy'));
  const transport = script.slice(script.indexOf('let proxyConfiguration;'), script.indexOf('function forgetSavedKey'));
  const protocols = script.slice(script.indexOf('function protocolCandidates'), script.indexOf('async function runMedia'));
  vm.runInContext(error + transport + protocols + '\nthis.api = {probeFetch, protocolCandidates, nativePath};', sandbox);
  return sandbox.api;
}
const target = 'https://api.example.com/v1/chat/completions';
const json = (data, status = 200) => new Response(JSON.stringify(data), { status });

test('unavailable backend prevents direct requests and can recover without reloading', async () => {
  const requests = [];
  let available = false;
  const api = connection(async (url, options) => {
    requests.push(url);
    if (url === '/api/config') {
      if (!available) throw new TypeError('Failed to fetch');
      return json({ proxyHosts: ['api.example.com'] });
    }
    assert.equal(url, '/api/proxy');
    assert.equal(options.headers.get('x-probe-target'), target);
    assert.equal(options.headers.get('authorization'), 'Bearer test-local-secret');
    return json({ choices: [] });
  });
  await assert.rejects(api.probeFetch(target), error => error.category === 'network' && /探针.*服务|探针.*后端/.test(error.message));
  assert.deepEqual(requests, ['/api/config']);
  available = true;
  assert.equal((await api.probeFetch(target, { headers: { authorization: 'Bearer test-local-secret' } })).status, 200);
  assert.deepEqual(requests, ['/api/config', '/api/config', '/api/proxy']);
});

test('HTTP and malformed configuration errors never silently enable direct access', async () => {
  for (const response of [json({ error: 'unavailable' }, 503), json({}), new Response('invalid json')]) {
    const requests = [];
    const api = connection(async url => { requests.push(url); return response; });
    await assert.rejects(api.probeFetch(target), error => error.category === 'network' && /探针/.test(error.message));
    assert.deepEqual(requests, ['/api/config']);
  }
});

test('an explicitly disabled proxy preserves direct mode', async () => {
  const requests = [];
  const api = connection(async url => { requests.push(url); return url === '/api/config' ? json({ proxyHosts: [] }) : json({ ok: true }); });
  await api.probeFetch(target);
  assert.deepEqual(requests, ['/api/config', target]);
});

test('proxy connection loss identifies the local backend and does not resend upstream', async () => {
  const requests = [];
  const api = connection(async url => {
    requests.push(url);
    if (url === '/api/config') return json({ proxyHosts: ['api.example.com'] });
    throw new TypeError('Failed to fetch');
  });
  await assert.rejects(api.probeFetch(target), error => error.category === 'network' && /探针/.test(error.message));
  assert.deepEqual(requests, ['/api/config', '/api/proxy']);
});

test('automatic capability protocol prioritizes the successful model list over the model name', () => {
  const api = connection(() => {});
  const candidates = (sources, model = 'gemini-probe', protocolMode = 'auto') => Array.from(api.protocolCandidates({ sources, model, protocolMode }));
  assert.deepEqual(candidates(['openai']), ['openai', 'gemini']);
  assert.deepEqual(candidates(['gemini'], 'custom-model'), ['gemini', 'openai']);
  assert.deepEqual(candidates(['openai', 'gemini']), ['gemini', 'openai']);
  assert.deepEqual(candidates([]), ['gemini', 'openai']);
  assert.deepEqual(candidates([], 'custom-model'), ['openai', 'gemini']);
  assert.deepEqual(candidates(['gemini'], 'gemini-probe', 'openai'), ['openai']);
});

test('native model aliases stay within one encoded URL path component', () => {
  const api = connection(() => {});
  assert.equal(api.nativePath({ nativeId: 'vet/gemini-4-argon' }), '/v1beta/models/vet%2Fgemini-4-argon:generateContent');
  assert.equal(api.nativePath({ nativeId: '次网逆/gemini-4-argon' }), '/v1beta/models/%E6%AC%A1%E7%BD%91%E9%80%86%2Fgemini-4-argon:generateContent');
});
