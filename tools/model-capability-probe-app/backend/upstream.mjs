import https from 'node:https';
import dns from 'node:dns/promises';
import { Readable } from 'node:stream';

async function abortable(promise, signal) {
  signal.throwIfAborted();
  let listener;
  try {
    return await Promise.race([promise, new Promise((_, reject) => {
      listener = () => reject(signal.reason);
      signal.addEventListener('abort', listener, { once: true });
    })]);
  } finally { signal.removeEventListener('abort', listener); }
}

// Fetch-compatible response with the same pinned-DNS and public-network boundary as the local proxy.
export function safeUpstream({ allowedHosts, validateTarget, isPublicAddress, pinnedLookup,
  resolve = dns.lookup, connect = https.request, timeoutMs = 150000, maximumBytes = 8 * 1024 * 1024 }) {
  return async (request, { signal, onHeaders } = {}) => {
    const combined = AbortSignal.any([signal || new AbortController().signal, AbortSignal.timeout(timeoutMs)]);
    const target = validateTarget(request.url, allowedHosts);
    const addresses = await abortable(resolve(target.hostname, { all: true, verbatim: true }), combined);
    combined.throwIfAborted();
    if (!addresses.length || addresses.some(item => !isPublicAddress(item.address))) throw new Error('上游地址解析到不允许的网络');
    return new Promise((resolveResponse, reject) => {
      const upstream = connect(target, { method: 'POST', headers: request.headers, servername: target.hostname,
        lookup: pinnedLookup(addresses), signal: combined }, response => {
        onHeaders?.();
        if (response.statusCode >= 300 && response.statusCode < 400) {
          response.resume(); upstream.destroy(); reject(new Error('上游重定向被拒绝')); return;
        }
        const headers = new Headers();
        for (const [name, value] of Object.entries(response.headers)) if (value !== undefined && !['transfer-encoding', 'content-length', 'content-encoding'].includes(name)) headers.set(name, String(value));
        const status = response.statusCode || 502;
        if (status < 200 || status >= 300) {
          const chunks = []; let size = 0, settled = false;
          const finish = () => {
            if (settled) return;
            settled = true; clearTimeout(timer);
            let content = Buffer.concat(chunks).toString('utf8');
            try { JSON.parse(content); } catch { content = JSON.stringify({ error: { message: content || `HTTP ${status}` } }); }
            resolveResponse(new Response(content, { status, headers: { 'content-type': 'application/json' } }));
            response.destroy(); upstream.destroy();
          };
          const timer = setTimeout(finish, 400);
          response.on('data', chunk => { if (size < 65536) chunks.push(Buffer.from(chunk).subarray(0, 65536 - size)); size += chunk.length; if (size >= 65536) finish(); });
          response.once('end', finish); response.once('error', finish);
          return;
        }
        let bytes = 0;
        const stream = Readable.toWeb(response).pipeThrough(new TransformStream({
          transform(chunk, controller) {
            bytes += chunk.byteLength;
            if (bytes > maximumBytes) { upstream.destroy(); throw new Error('上游响应超过大小限制'); }
            controller.enqueue(chunk);
          }
        }));
        resolveResponse(new Response([204, 205, 304].includes(status) ? null : stream, { status, headers }));
      });
      upstream.once('error', reject);
      upstream.end(JSON.stringify(request.body));
    });
  };
}
