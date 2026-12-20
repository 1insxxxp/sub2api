import test from 'node:test';
import assert from 'node:assert/strict';
import dns from 'node:dns/promises';
import https from 'node:https';
import { PassThrough } from 'node:stream';
import { isPublicAddress, validateTarget, createApp, pinnedLookup } from '../server.mjs';

test('public address validation blocks private and mapped addresses', () => {
  for (const address of ['127.0.0.1', '10.1.1.1', '169.254.169.254', '192.168.2.1', '100.64.0.1', '::1', '::ffff:127.0.0.1', 'fc00::1', 'fe80::1']) assert.equal(isPublicAddress(address), false, address);
  for (const address of ['8.8.8.8', '2606:4700:4700::1111']) assert.equal(isPublicAddress(address), true, address);
});

test('proxy targets require HTTPS and an exact configured hostname', () => {
  assert.throws(() => validateTarget('http://example.com/v1/models', ['example.com']));
  assert.throws(() => validateTarget('https://example.com.evil.test/v1/models', ['example.com']));
  assert.throws(() => validateTarget('https://user:pass@example.com/v1/models', ['example.com']));
  assert.throws(() => validateTarget('https://example.com/v1/models?key=secret', ['example.com']));
  assert.throws(() => validateTarget('https://example.com/admin/settings', ['example.com']));
  assert.throws(() => validateTarget('https://example.com:8443/v1/models', ['example.com']));
  assert.equal(validateTarget('https://example.com/v1/models?limit=1000', ['example.com']).hostname, 'example.com');
});

test('cross-site proxy calls are rejected before resolving upstream', async () => {
  const server = createApp({ allowedHosts: ['example.com'] });
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
  try {
    const response = await fetch(`http://127.0.0.1:${server.address().port}/api/proxy`, {
      method: 'POST', headers: { 'sec-fetch-site': 'cross-site', 'x-probe-target': 'https://example.com/v1/models', 'x-probe-method': 'GET' }
    });
    assert.equal(response.status, 403);
  } finally { await new Promise(resolve => server.close(resolve)); }
});

test('health and config do not expose environment secrets and proxy is disabled by default', async () => {
  const server = createApp({ allowedHosts: [] });
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
  try {
    const base = `http://127.0.0.1:${server.address().port}`;
    assert.equal((await (await fetch(base + '/api/health')).json()).status, 'ok');
    assert.deepEqual((await (await fetch(base + '/api/config')).json()).proxyHosts, []);
    assert.equal((await fetch(base + '/api/proxy', { method: 'POST' })).status, 403);
  } finally { await new Promise(resolve => server.close(resolve)); }
});

test('local proxy mode requires the loopback origin and browser same-origin signal', async () => {
  const server = createApp({ allowedHosts: ['*'] });
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
  try {
    const base = `http://127.0.0.1:${server.address().port}`;
    const headers = { 'x-probe-target': 'https://127.0.0.1/v1/models', 'x-probe-method': 'GET' };
    const untrusted = await fetch(base + '/api/proxy', { method: 'POST', headers });
    assert.equal(untrusted.status, 403);
    assert.match((await untrusted.json()).error, /本机转发/);
    const browser = await fetch(base + '/api/proxy', { method: 'POST', headers: { ...headers, origin: base, 'sec-fetch-site': 'same-origin' } });
    assert.equal(browser.status, 403);
    assert.match((await browser.json()).error, /域名/);
    assert.equal(validateTarget('https://example.com/v1/models', ['*']).hostname, 'example.com');
    assert.throws(() => validateTarget('https://127.0.0.1/v1/models', ['*']));
  } finally { await new Promise(resolve => server.close(resolve)); }
});


test('pinned DNS lookup supports Node single and multiple address requests', () => {
  const addresses = [{ address: '8.8.8.8', family: 4 }, { address: '1.1.1.1', family: 4 }];
  const lookup = pinnedLookup(addresses);
  lookup('example.com', {}, (error, address, family) => { assert.equal(error, null); assert.equal(address, '8.8.8.8'); assert.equal(family, 4); });
  lookup('example.com', { all: true }, (error, result) => { assert.equal(error, null); assert.deepEqual(result, addresses); });
});

test('native query authentication is added only after target validation and stays out of the client URL', async t => {
  let resolutions = 0;
  t.mock.method(dns, 'lookup', async () => { resolutions++; return [{ address: '8.8.8.8', family: 4 }]; });
  const requests = [];
  t.mock.method(https, 'request', (target, options, callback) => {
    requests.push({ target: new URL(target), options });
    const request = new PassThrough();
    request.once('finish', () => {
      const response = new PassThrough(); response.statusCode = 200; response.headers = { 'content-type': 'application/json' };
      callback(response); response.end('{"ok":true}');
    });
    return request;
  });
  const server = createApp({ allowedHosts: ['example.com'] });
  await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
  try {
    const base = `http://127.0.0.1:${server.address().port}`;
    const headers = { 'x-probe-target': 'https://example.com/v1beta/models/gemini-test:generateContent',
      'x-probe-method': 'POST', 'x-probe-native-query-key': '1', authorization: 'Bearer synthetic-test-secret', 'content-type': 'application/json' };
    const response = await fetch(base + '/api/proxy', { method: 'POST', headers, body: '{}' });
    assert.deepEqual(await response.json(), { ok: true });
    assert.equal(requests[0].target.searchParams.get('key'), 'synthetic-test-secret');
    assert.equal(requests[0].options.headers.authorization, headers.authorization);
    assert.equal(requests[0].options.headers['x-probe-native-query-key'], undefined);
    assert.equal(headers['x-probe-target'].includes('secret'), false);
    assert.equal(resolutions, 1);
    const unsafe = await fetch(base + '/api/proxy', { method: 'POST', headers: { ...headers, 'x-probe-target': headers['x-probe-target'] + '?key=synthetic-test-secret' }, body: '{}' });
    assert.equal(unsafe.status, 403); assert.equal(resolutions, 1);
    const wrongProtocol = await fetch(base + '/api/proxy', { method: 'POST', headers: { ...headers, 'x-probe-target': 'https://example.com/v1/chat/completions' }, body: '{}' });
    assert.equal(wrongProtocol.status, 400); assert.equal(requests.length, 1);
  } finally { await new Promise(resolve => server.close(resolve)); }
});
