import test from 'node:test';
import assert from 'node:assert/strict';
import { createApp, validateTarget } from '../server.mjs';
import { fingerprintRequest, collectFingerprint, localDetector, safeFingerprintSend } from '../fingerprint.mjs';

const config = { root: 'https://api.example.com/proxy', key: 'test-fingerprint-secret', model: 'vet/gemini-probe', protocol: 'openai' };
const numbers = n => Array.from({ length: n }, (_, i) => String(1 + (i * 37 + 13) % 355)).join(', ');

test('builds compatible and encoded Gemini challenges without putting credentials in URLs', () => {
  const challenge = { prompt: 'choose numbers', expected_count: 300 };
  const chat = fingerprintRequest(config, challenge);
  assert.equal(chat.url, 'https://api.example.com/proxy/v1/chat/completions');
  assert.equal(chat.body.messages[0].content, challenge.prompt);
  assert.equal(chat.body.stream, true);
  const gemini = fingerprintRequest({ ...config, protocol: 'gemini' }, challenge);
  assert.equal(gemini.url, 'https://api.example.com/proxy/v1beta/models/vet%2Fgemini-probe:streamGenerateContent?alt=sse');
  assert.equal(gemini.headers['x-goog-api-key'], config.key);
  assert.ok(!gemini.url.includes(config.key));
  assert.equal(validateTarget(gemini.url, ['api.example.com']).pathname.endsWith(':streamGenerateContent'), true);
});

test('collects three concurrent samples with the reference request shape', async () => {
  const events = []; let active = 0, peak = 0;
  const challenges = [0, 1, 2].map(i => ({ prompt: 'numbers', expected_count: 300 + i }));
  const detector = { builtAt: 'test-bank', analyze(outputs) { assert.equal(outputs.length, 3); return { decision: 'scored', prediction_name: 'Reference model', results: [] }; } };
  const result = await collectFingerprint(config, {
    detector, challenges, emit: e => events.push(e), signal: new AbortController().signal,
    send: async (_request, { challenge, onProgress }) => { active++; peak = Math.max(peak, active); onProgress({ count: 42, milliseconds: 4 }); await new Promise(r => setTimeout(r, 5)); active--; return { data: { choices: [{ message: { content: numbers(challenge.expected_count) }, finish_reason: 'stop' }] }, status: 200, milliseconds: 10 }; }
  });
  assert.equal(peak, 3);
  assert.equal(events.filter(e => e.type === 'sample' && e.state === 'complete').length, 3);
  assert.equal(events.filter(e => e.type === 'sample' && e.count === 42).length, 3);
  assert.equal(result.analysis.decision, 'scored');
  assert.equal(result.referenceBuiltAt, 'test-bank');
});

test('emits elapsed progress while an upstream request is still waiting for its first byte', async () => {
  const events = [];
  const result = await collectFingerprint(config, {
    detector: { builtAt: 'test', analyze() { return { decision: 'scored', results: [] }; } },
    challenges: [{ prompt: 'numbers', expected_count: 100 }],
    emit: event => events.push(event), signal: new AbortController().signal,
    send: async (_request, { signal }) => {
      await new Promise((resolve, reject) => {
        const timer = setTimeout(resolve, 1150);
        signal.addEventListener('abort', () => { clearTimeout(timer); reject(signal.reason); }, { once: true });
      });
      return { status: 200, milliseconds: 1150, data: { choices: [{ message: { content: numbers(100) }, finish_reason: 'stop' }] } };
    }
  });
  assert.ok(events.some(event => event.type === 'sample' && event.state === 'waiting' && event.milliseconds >= 900));
  assert.equal(result.samples[0].state, 'complete');
});

test('unfinished JSON samples remain visible and secrets are redacted', async () => {
  let call = 0; const events = [];
  const result = await collectFingerprint(config, {
    detector: { builtAt: 'test', analyze() { return { decision: 'partial', results: [] }; } },
    challenges: [0, 1, 2].map(() => ({ prompt: 'numbers', expected_count: 300 })),
    emit: e => events.push(e), signal: new AbortController().signal,
    send: async () => {
      const i = call++;
      if (i === 0) throw new Error('rejected ' + config.key);
      return { status: 200, milliseconds: 1, data: { choices: [{ message: { content: numbers(300) }, finish_reason: i === 1 ? 'length' : 'stop' }] } };
    }
  });
  assert.deepEqual(result.samples.map(s => s.state), ['failed', 'failed', 'complete']);
  assert.ok(!JSON.stringify(events).includes(config.key));
  assert.equal(result.analysis.decision, 'partial');
});

test('cancellation never produces a model ranking', async () => {
  const controller = new AbortController(); controller.abort();
  await assert.rejects(collectFingerprint(config, { detector: { analyze() { throw new Error('should not score'); } }, challenges: [], signal: controller.signal, emit() {}, send() {} }), /abort/i);
});

async function withServer(options, run) {
  const server = createApp(options);
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
  const base = `http://127.0.0.1:${server.address().port}`;
  try { await run(base); } finally { await new Promise(resolve => server.close(resolve)); }
}

test('fingerprint endpoint enforces local origin and allow list before loading data or spending tokens', async () => {
  let loads = 0;
  await withServer({ allowedHosts: ['*'], fingerprintDependencies: { load: async () => { loads++; throw new Error('unexpected'); } } }, async base => {
    const request = headers => fetch(base + '/api/fingerprint', { method: 'POST', headers: { 'content-type': 'application/json', ...headers }, body: JSON.stringify(config) });
    assert.equal((await request({})).status, 403);
    const response = await fetch(base + '/api/fingerprint', { method: 'POST', headers: { 'content-type': 'application/json', origin: base, 'sec-fetch-site': 'same-origin' }, body: JSON.stringify({ ...config, root: 'https://127.0.0.1' }) });
    assert.equal(response.status, 400);
    assert.equal(loads, 0);
  });
});

test('fingerprint route streams loading, sample progress and final result', async () => {
  const detector = { builtAt: 'test-bank', analyze() { return { decision: 'scored', prediction_name: 'Test reference', results: [] }; } };
  await withServer({ allowedHosts: ['*'], fingerprintDependencies: {
    load: async () => detector,
    send: async (_request, { challenge }) => ({ status: 200, milliseconds: 1, data: { choices: [{ message: { content: numbers(challenge.expected_count) }, finish_reason: 'stop' }] } })
  } }, async base => {
    const response = await fetch(base + '/api/fingerprint', { method: 'POST', headers: { 'content-type': 'application/json', origin: base, 'sec-fetch-site': 'same-origin' }, body: JSON.stringify(config) });
    assert.equal(response.status, 200);
    const events = (await response.text()).trim().split('\n').map(JSON.parse);
    assert.equal(events[0].type, 'loading');
    assert.equal(events.at(-1).type, 'result');
    assert.equal(events.at(-1).result.analysis.prediction_name, 'Test reference');
    assert.ok(!JSON.stringify(events).includes(config.key));
  });
});


test('pinned reference package loads and scores locally without downloading data', async () => {
  const detector = await localDetector();
  assert.ok(detector.builtAt);
  const analysis = detector.analyze([0, 1, 2].map(i => ({ text: numbers(300 + i), expected_count: 300 + i })));
  assert.ok(analysis.decision === undefined || ['partial', 'not_model', 'unscorable'].includes(analysis.decision));
  assert.ok(analysis.results.length > 0);
  assert.equal(typeof analysis.method, 'string');
});

test('private DNS results are rejected before opening an upstream connection', async () => {
  let connections = 0;
  const send = safeFingerprintSend({ allowedHosts: ['example.com'], validateTarget: raw => new URL(raw),
    isPublicAddress: () => false, pinnedLookup: () => {}, resolve: async () => [{ address: '127.0.0.1', family: 4 }],
    connect() { connections++; throw new Error('should never connect'); } });
  await assert.rejects(send({ url: 'https://example.com/v1/chat/completions' }, { signal: new AbortController().signal }), /不允许的网络/);
  assert.equal(connections, 0);
});

test('cross-site, disabled proxy and malformed requests never load the reference bank', async () => {
  let loaded = false;
  const deps = { load: async () => { loaded = true; } };
  await withServer({ allowedHosts: [], fingerprintDependencies: deps }, async base => {
    assert.equal((await fetch(base + '/api/fingerprint', { method: 'POST' })).status, 403);
  });
  await withServer({ allowedHosts: ['api.example.com'], fingerprintDependencies: deps }, async base => {
    const headers = { 'content-type': 'application/json', origin: base, 'sec-fetch-site': 'same-origin' };
    assert.equal((await fetch(base + '/api/fingerprint', { method: 'POST', headers: { ...headers, origin: 'https://other.example' }, body: JSON.stringify(config) })).status, 403);
    assert.equal((await fetch(base + '/api/fingerprint', { method: 'POST', headers, body: '{broken' })).status, 400);
    assert.equal((await fetch(base + '/api/fingerprint', { method: 'POST', headers, body: JSON.stringify({ ...config, key: '' }) })).status, 400);
    assert.equal((await fetch(base + '/api/fingerprint', { method: 'POST', headers, body: JSON.stringify({ ...config, root: 'https://not-allowed.example' }) })).status, 400);
    assert.equal(loaded, false);
  });
});

test('a failed reference load can be retried and never issues model requests', async () => {
  let loads = 0, sends = 0;
  await withServer({ allowedHosts: ['*'], fingerprintDependencies: { load: async () => { loads++; throw new Error('reference load failed'); }, send: () => { sends++; } } }, async base => {
    for (let i = 0; i < 2; i++) {
      const response = await fetch(base + '/api/fingerprint', { method: 'POST', headers: { 'content-type': 'application/json', origin: base, 'sec-fetch-site': 'same-origin' }, body: JSON.stringify(config) });
      const events = (await response.text()).trim().split('\n').map(JSON.parse);
      assert.equal(events.at(-1).type, 'error');
      assert.match(events.at(-1).error, /reference load failed/);
    }
    assert.equal(loads, 2); assert.equal(sends, 0);
  });
});

test('disconnect cancels upstream work, concurrent runs are rejected, and a new run can recover', async () => {
  let started; const waiting = new Promise(resolve => { started = resolve; }); let cancelled = 0;
  const detector = { builtAt: 'test', analyze() { throw new Error('cancelled runs must never be scored'); } };
  await withServer({ allowedHosts: ['*'], fingerprintDependencies: { load: async () => detector,
    send: (_request, { signal }) => new Promise((_, reject) => { started(); signal.addEventListener('abort', () => { cancelled++; reject(signal.reason); }, { once: true }); })
  } }, async base => {
    const headers = { 'content-type': 'application/json', origin: base, 'sec-fetch-site': 'same-origin' };
    const controller = new AbortController();
    const response = await fetch(base + '/api/fingerprint', { method: 'POST', headers, body: JSON.stringify(config), signal: controller.signal });
    await waiting;
    assert.equal((await fetch(base + '/api/fingerprint', { method: 'POST', headers, body: JSON.stringify(config) })).status, 409);
    controller.abort(); await response.body.cancel().catch(() => {});
    for (let i = 0; i < 30 && cancelled !== 3; i++) await new Promise(resolve => setTimeout(resolve, 10));
    assert.equal(cancelled, 3);
    const retry = new AbortController();
    const next = await fetch(base + '/api/fingerprint', { method: 'POST', headers, body: JSON.stringify(config), signal: retry.signal });
    assert.equal(next.status, 200); retry.abort(); await next.body.cancel().catch(() => {});
  });
});

test('transport reports early HTTP errors, caps responses, and cancels stalled upstream requests', async () => {
  const http = await import('node:http');
  const upstream = http.createServer((req, res) => {
    if (req.url === '/error') { res.writeHead(522, { 'content-type': 'application/json' }); res.write('{'); return; }
    if (req.url === '/stream' || req.url === '/gemini-stream') {
      res.writeHead(200, { 'content-type': 'text/event-stream' });
      if (req.url === '/gemini-stream') {
        res.write('data: ' + JSON.stringify({ modelVersion: 'gemini-test', candidates: [{ content: { parts: [{ text: '12, 34' }] } }] }) + '\n\n');
        setTimeout(() => res.end('data: ' + JSON.stringify({ candidates: [{ content: { parts: [{ text: ', 56' }] }, finishReason: 'STOP' }], usageMetadata: { totalTokenCount: 20 } }) + '\n\n'), 15);
      } else {
        res.write('data: ' + JSON.stringify({ model: 'test-model', choices: [{ delta: { content: '12, 34' } }] }) + '\n\n');
        setTimeout(() => res.end('data: ' + JSON.stringify({ choices: [{ delta: { content: ', 56' }, finish_reason: 'stop' }] }) + '\n\ndata: [DONE]\n\n'), 15);
      }
      return;
    }
    if (req.url === '/large') { res.writeHead(200); res.end('x'.repeat(1024 * 1024 + 1)); return; }
    if (req.url === '/redirect') { res.writeHead(302, { location: 'https://127.0.0.1/private' }); res.end('{}'); return; }
    res.writeHead(200); res.flushHeaders();
  });
  await new Promise(resolve => upstream.listen(0, '127.0.0.1', resolve));
  const options = {
    allowedHosts: ['example.com'], validateTarget: raw => new URL(raw), isPublicAddress: () => true,
    resolve: async () => [{ address: '8.8.8.8', family: 4 }], pinnedLookup: () => {},
    connect: (url, config, callback) => http.request(`http://127.0.0.1:${upstream.address().port}${url.pathname}`, { method: 'POST', signal: config.signal }, callback)
  };
  const request = endpoint => ({ url: 'https://example.com/' + endpoint, headers: {}, body: { stream: true } });
  try {
    const send = safeFingerprintSend(options);
    const started = performance.now();
    await assert.rejects(send(request('error'), { signal: new AbortController().signal }), error => error.status === 522);
    assert.ok(performance.now() - started < 3000);
    await assert.rejects(send(request('large'), { signal: new AbortController().signal }), /1 MiB/);
    const progress = [];
    const streamed = await send(request('stream'), { signal: new AbortController().signal, protocol: 'openai', onProgress: event => progress.push(event) });
    assert.equal(streamed.data.choices[0].message.content, '12, 34, 56');
    assert.equal(streamed.data.model, 'test-model');
    assert.ok(progress.some(event => event.count >= 1));
    const gemini = await send(request('gemini-stream'), { signal: new AbortController().signal, protocol: 'gemini' });
    assert.equal(gemini.data.candidates[0].content.parts[0].text, '12, 34, 56');
    assert.equal(gemini.data.modelVersion, 'gemini-test');
    assert.deepEqual(gemini.data.usageMetadata, { totalTokenCount: 20 });
    await assert.rejects(send(request('redirect'), { signal: new AbortController().signal }), error => error.status === 302);
    const controller = new AbortController();
    const stalled = send(request('stall'), { signal: controller.signal, onHeaders: () => controller.abort() });
    await assert.rejects(stalled, /abort/i);
    await assert.rejects(safeFingerprintSend({ ...options, timeoutMs: 25 })(request('stall'), { signal: new AbortController().signal }), /150 秒/);
  } finally { upstream.closeAllConnections(); await new Promise(resolve => upstream.close(resolve)); }
});


test('credential redaction preserves event field names and JSON escaping', async () => {
  const detector = { builtAt: 'type-reference', analyze() { return { decision: 'scored', results: [] }; } };
  await withServer({ allowedHosts: ['*'], fingerprintDependencies: { load: async () => detector,
    send: async () => { throw new Error('echo type'); }
  } }, async base => {
    const response = await fetch(base + '/api/fingerprint', { method: 'POST', headers: { 'content-type': 'application/json', origin: base, 'sec-fetch-site': 'same-origin' }, body: JSON.stringify({ ...config, key: 'type' }) });
    const events = (await response.text()).trim().split('\n').map(JSON.parse);
    assert.equal(events[0].type, 'loading');
    assert.equal(events.at(-1).type, 'result');
    assert.ok(!events.find(e => e.state === 'failed').error.includes('echo type'));
  });
});
