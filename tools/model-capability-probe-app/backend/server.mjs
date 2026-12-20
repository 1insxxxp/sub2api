import http from 'node:http';
import { createFingerprintHandler } from './fingerprint.mjs';
import https from 'node:https';
import dns from 'node:dns/promises';
import net from 'node:net';
import fs from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const here = path.dirname(fileURLToPath(import.meta.url));
const frontend = path.resolve(here, '../frontend');
const blocked = new net.BlockList();
for (const [address, prefix, type] of [
  ['0.0.0.0', 8, 'ipv4'], ['10.0.0.0', 8, 'ipv4'], ['100.64.0.0', 10, 'ipv4'],
  ['127.0.0.0', 8, 'ipv4'], ['169.254.0.0', 16, 'ipv4'], ['172.16.0.0', 12, 'ipv4'],
  ['192.0.0.0', 24, 'ipv4'], ['192.0.2.0', 24, 'ipv4'], ['192.88.99.0', 24, 'ipv4'],
  ['192.168.0.0', 16, 'ipv4'], ['198.18.0.0', 15, 'ipv4'], ['198.51.100.0', 24, 'ipv4'],
  ['203.0.113.0', 24, 'ipv4'], ['224.0.0.0', 4, 'ipv4'], ['240.0.0.0', 4, 'ipv4'],
  ['2001:db8::', 32, 'ipv6'], ['2001::', 32, 'ipv6'], ['2002::', 16, 'ipv6']
]) blocked.addSubnet(address, prefix, type);

export function isPublicAddress(address) {
  const family = net.isIP(address);
  if (family === 4) return !blocked.check(address, 'ipv4');
  if (family === 6) {
    // Restrict IPv6 to global unicast and reject IPv4-mapped and transition ranges.
    const first = parseInt(address.split(':')[0] || '0', 16);
    return first >= 0x2000 && first <= 0x3fff && !blocked.check(address, 'ipv6');
  }
  return false;
}

export function validateTarget(raw, allowedHosts) {
  let target;
  try { target = new URL(raw); } catch { throw new Error('无效的上游地址'); }
  if (target.protocol !== 'https:' || target.username || target.password || target.hash || target.port && target.port !== '443') throw new Error('上游地址必须使用标准 HTTPS，且不能包含认证信息');
  if ((!allowedHosts.includes('*') && !allowedHosts.includes(target.hostname.toLowerCase())) || net.isIP(target.hostname.replace(/^\[|\]$/g, ''))) throw new Error('上游域名不在允许列表中');
  for (const key of target.searchParams.keys()) if (/key|token|auth|secret|password/i.test(key)) throw new Error('地址中不能包含密钥');
  if (!/^\/(?:[^/]+\/)*(?:v1|v1beta)\/(?:models(?:\/[^/]+(?::generateContent)?)?|chat\/completions|responses|messages|audio\/transcriptions)\/?$/.test(target.pathname)) throw new Error('不支持的上游接口');
  return target;
}

export function pinnedLookup(addresses) {
  return (_hostname, options, callback) => {
    if (options?.all) return callback(null, addresses);
    callback(null, addresses[0].address, addresses[0].family);
  };
}

function json(res, status, body) {
  res.writeHead(status, { 'Content-Type': 'application/json; charset=utf-8', 'Cache-Control': 'no-store', 'X-Content-Type-Options': 'nosniff' });
  res.end(JSON.stringify(body));
}

async function proxy(req, res, allowedHosts) {
  if (!allowedHosts.length) return json(res, 403, { error: '服务端转发未启用' });
  if (req.headers['sec-fetch-site'] === 'cross-site') return json(res, 403, { error: '不允许跨站请求' });
  if (allowedHosts.includes('*')) {
    const host = req.headers.host || '';
    const origin = req.headers.origin || '';
    if (!/^127\.0\.0\.1:\d+$/.test(host) || origin !== `http://${host}` || req.headers['sec-fetch-site'] !== 'same-origin') return json(res, 403, { error: '本机转发仅允许本页面调用' });
  }
  let target;
  try { target = validateTarget(req.headers['x-probe-target'], allowedHosts); }
  catch (error) { return json(res, 403, { error: error.message }); }
  const method = req.headers['x-probe-method'];
  if (!['GET', 'POST'].includes(method)) return json(res, 400, { error: '不支持的请求方法' });
  let addresses;
  try { addresses = await dns.lookup(target.hostname, { all: true, verbatim: true }); }
  catch { return json(res, 502, { error: '上游域名解析失败' }); }
  if (!addresses.length || addresses.some(item => !isPublicAddress(item.address))) return json(res, 403, { error: '上游地址解析到不允许的网络' });
  if (req.destroyed) return;
  const headers = { accept: 'application/json' };
  for (const name of ['content-type', 'authorization', 'x-goog-api-key']) if (req.headers[name]) headers[name] = req.headers[name];
  if (req.headers['x-probe-native-query-key'] === '1') {
    if (!/\/models\/[^/]+:generateContent$/.test(target.pathname) || !/^Bearer \S+$/.test(headers.authorization || '')) return json(res, 400, { error: '原生查询认证参数无效' });
    target.searchParams.set('key', headers.authorization.slice(7));
  }
  const upstream = https.request(target, {
    method, headers, servername: target.hostname,
    lookup: pinnedLookup(addresses),
    timeout: 155000
  }, response => {
    if (response.statusCode >= 300 && response.statusCode < 400) { response.resume(); return json(res, 502, { error: '上游重定向被拒绝' }); }
    const outgoing = { 'content-type': response.headers['content-type'] || 'application/octet-stream', 'cache-control': 'no-store', 'x-content-type-options': 'nosniff' };
    for (const name of ['x-request-id', 'x-goog-request-id', 'x-vertex-instance']) if (response.headers[name]) outgoing[name] = response.headers[name];
    res.writeHead(response.statusCode, outgoing);
    let size = 0;
    response.on('data', chunk => { size += chunk.length; if (size > 8 * 1024 * 1024) { response.destroy(); res.destroy(); } });
    response.on('error', () => res.destroy());
    response.pipe(res);
  });
  let size = 0;
  req.on('data', chunk => { size += chunk.length; if (size > 12 * 1024 * 1024) { upstream.destroy(); req.destroy(); } });
  req.on('aborted', () => upstream.destroy());
  res.on('close', () => { if (!res.writableFinished) upstream.destroy(); });
  upstream.on('timeout', () => upstream.destroy());
  upstream.on('error', () => { if (!res.headersSent) json(res, 502, { error: '上游请求失败或超时' }); else res.destroy(); });
  req.pipe(upstream);
}

export function createApp({ allowedHosts = [], fingerprintDependencies = {} } = {}) {
  const fingerprint = createFingerprintHandler({ allowedHosts, validateTarget, isPublicAddress, pinnedLookup, ...fingerprintDependencies });
  return http.createServer(async (req, res) => {
    res.setHeader('Referrer-Policy', 'no-referrer');
    res.setHeader('X-Frame-Options', 'DENY');
    if (req.url === '/api/health' && req.method === 'GET') return json(res, 200, { status: 'ok' });
    if (req.url === '/api/config' && req.method === 'GET') return json(res, 200, { proxyHosts: allowedHosts });
    if (req.url === '/api/fingerprint' && req.method === 'POST') return fingerprint(req, res);
    if (req.url === '/api/proxy' && req.method === 'POST') return proxy(req, res, allowedHosts);
    if (req.url?.startsWith('/api/')) return json(res, 404, { error: '接口不存在' });
    if (!['GET', 'HEAD'].includes(req.method)) return json(res, 405, { error: '不支持的请求方法' });
    const files = { '/': ['index.html', 'text/html; charset=utf-8'], '/index.html': ['index.html', 'text/html; charset=utf-8'], '/app.js': ['app.js', 'text/javascript; charset=utf-8'], '/channel-reference.js': ['channel-reference.js', 'text/javascript; charset=utf-8'], '/channel-runner.js': ['channel-runner.js', 'text/javascript; charset=utf-8'], '/fingerprint.js': ['fingerprint.js', 'text/javascript; charset=utf-8'], '/style.css': ['style.css', 'text/css; charset=utf-8'] };
    const file = files[new URL(req.url, 'http://localhost').pathname];
    if (!file) return json(res, 404, { error: '页面不存在' });
    try {
      const content = await fs.readFile(path.join(frontend, file[0]));
      res.writeHead(200, { 'Content-Type': file[1], 'Cache-Control': 'no-store', 'X-Content-Type-Options': 'nosniff', 'Content-Security-Policy': "default-src 'self'; connect-src 'self' https: http:; img-src 'self' data: blob:; media-src 'self' data: blob:; style-src 'self' 'unsafe-inline'; script-src 'self'; base-uri 'none'; frame-ancestors 'none'" });
      res.end(req.method === 'HEAD' ? undefined : content);
    } catch { json(res, 500, { error: '页面资源不可用' }); }
  });
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const allowedHosts = (process.env.PROBE_PROXY_HOSTS || '').split(',').map(value => value.trim().toLowerCase()).filter(Boolean);
  const port = Number(process.env.PORT || 4173);
  const host = process.env.HOST || '127.0.0.1';
  if (process.env.PROBE_LOCAL_PROXY === '1' && host === '127.0.0.1') allowedHosts.push('*');
  createApp({ allowedHosts }).listen(port, host, () => console.log(`模型能力探针已启动，端口 ${port}`));
}
