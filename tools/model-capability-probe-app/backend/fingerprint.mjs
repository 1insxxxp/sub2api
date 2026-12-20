import https from 'node:https';
import { createHash } from 'node:crypto';
import dns from 'node:dns/promises';
import path from 'node:path';
import fs from 'node:fs/promises';
import { decompress } from 'fzstd';
import { createRequire } from 'node:module';
import { decodeDetector } from '../vendor/dubias/detector-codec.mjs';
import { analyzeSharedOutputs } from '../vendor/dubias/shared-detector.mjs';
import { generateChallenges } from '../vendor/dubias/challenge-browser.mjs';
import { parseNumbers } from '../vendor/dubias/fingerprint-core.mjs';
import { complete, endpoint } from '../vendor/dubias/detection.mjs';
import { completionBody, completionHeaders, isOpenCodeUrl, openCodeSessionId } from '../vendor/dubias/completion-request.mjs';
import { probeTokenizer } from '../vendor/dubias/tokenizer-probe.mjs';
import { promptRenderer } from '../vendor/dubias/prompt-image.mjs';
import { safeUpstream } from './upstream.mjs';

const require = createRequire(import.meta.url);
let detectorPromise;
export function localDetector() {
  // Decode the pinned package locally. loadDetector's URL mode would fetch external data.
  detectorPromise ||= (async () => {
    const directory = path.dirname(require.resolve('lmfpd-data/package.json'));
    const bundle = await fs.readFile(path.join(directory, 'bundle.json'));
    const metadata = JSON.parse(bundle);
    const chunks = await Promise.all(metadata.files['shared_detector.bin'].parts.map(part => fs.readFile(path.join(directory, 'chunks', part))));
    const compressed = Buffer.concat(chunks);
    const digest = createHash('sha256').update(compressed).digest('hex');
    if (digest !== '615713c4b480d8a03a1325d5c2ec279ff98c93389224fae3b1ffb3b8dc44faa7') throw new Error('模型指纹参考库完整性校验失败');
    const detector = decodeDetector(decompress(compressed));
    return { builtAt: metadata.built_at, analyze: outputs => analyzeSharedOutputs(outputs, metadata, detector, { allowPartial: true }) };
  })().catch(error => { detectorPromise = undefined; throw error; });
  return detectorPromise;
}
async function withAbort(promise, signal) {
  signal.throwIfAborted();
  let stop;
  const aborted = new Promise((_, reject) => { stop = () => reject(signal.reason); signal.addEventListener('abort', stop, { once: true }); });
  try { return await Promise.race([promise, aborted]); }
  finally { signal.removeEventListener('abort', stop); }
}
const redact = (value, key) => String(value ?? '').split(key).join('[密钥已隐藏]').slice(0, 2000);

export function fingerprintConfig(config) {
  return { baseUrl: config.root + (config.protocol === 'gemini' ? '/v1beta' : '/v1'), apiKey: config.key,
    model: config.model, format: config.protocol, effort: config.effort || '', serviceTier: config.serviceTier || 'default',
    stream: config.stream !== false, parallel: config.parallel !== false, relaxed: config.relaxed !== false };
}
function requestUrl(api) {
  // Preserve the existing gateway alias extension. Ordinary model IDs use the reference URL builder unchanged.
  if (api.format === 'gemini' && api.model.replace(/^models\//, '').includes('/')) {
    return api.baseUrl + '/models/' + encodeURIComponent(api.model.replace(/^models\//, '')) + (api.stream ? ':streamGenerateContent?alt=sse' : ':generateContent');
  }
  return endpoint(api);
}
export function fingerprintHeaders(api, url) {
  const headers = completionHeaders(api, api.apiKey, api.stream);
  if (api.format === 'responses' && url === 'https://openrouter.ai/api/v1/responses') headers['X-OpenRouter-Metadata'] = 'enabled';
  if (isOpenCodeUrl(url)) headers['x-opencode-session'] = openCodeSessionId();
  if (api.format === 'anthropic') headers['anthropic-dangerous-direct-browser-access'] = 'true';
  return headers;
}
function browserBody(api, body) {
  const result = { ...body };
  if (api.format === 'openai') delete result.max_tokens;
  if (api.format === 'responses') delete result.max_output_tokens;
  return result;
}
export function fingerprintRequest(config, challenge) {
  const api = fingerprintConfig(config), body = completionBody(api, challenge.prompt);
  if (api.format === 'openai' && api.stream) body.stream_options = { include_usage: true };
  return { url: requestUrl(api), headers: fingerprintHeaders(api, requestUrl(api)), body: browserBody(api, body) };
}
let imageRendererPromise;
async function imageRenderer() {
  imageRendererPromise ||= fs.readFile(new URL('../vendor/dubias/prompt-font.otf', import.meta.url))
    .then(bytes => promptRenderer(bytes.buffer.slice(bytes.byteOffset, bytes.byteOffset + bytes.byteLength)))
    .catch(error => { imageRendererPromise = undefined; throw error; });
  return imageRendererPromise;
}

export async function collectFingerprint(config, { detector, challenges = generateChallenges(3), send, emit, signal }) {
  signal.throwIfAborted();
  const api = fingerprintConfig(config);
  const samples = challenges.map(challenge => ({ state: 'queued', expected_count: challenge.expected_count, count: 0 }));
  const started = challenges.map(() => performance.now());
  const update = (index, patch) => {
    Object.assign(samples[index], patch);
    const safe = JSON.parse(JSON.stringify(samples[index], (_name, value) => typeof value === 'string' ? value.split(config.key).join('[密钥已隐藏]') : value));
    emit({ type: 'sample', index, ...safe });
  };
  samples.forEach((sample, index) => update(index, sample));
  const heartbeat = setInterval(() => samples.forEach((sample, index) => {
    if (['waiting', 'receiving'].includes(sample.state)) update(index, { milliseconds: Math.round(performance.now() - started[index]) });
  }), 1000);
  const outputs = challenges.map(challenge => ({ text: '', expected_count: challenge.expected_count }));
  const transportFor = challenge => async (url, requestConfig, body, combined) => {
    const request = { url: api.format === 'gemini' ? requestUrl(api) : url,
      headers: fingerprintHeaders(requestConfig, api.format === 'gemini' ? requestUrl(api) : url), body: browserBody(requestConfig, body) };
    // The only networking implementation is injected here. The reference website is never a relay.
    const index = challenges.indexOf(challenge);
    const response = await send(request, { challenge, protocol: api.format, signal: combined,
      onHeaders: () => update(index, { state: 'receiving' }),
      onProgress: progress => update(index, { state: 'receiving', count: progress.count, milliseconds: progress.milliseconds }) });
    return response instanceof Response ? response : new Response(JSON.stringify(response.data), { status: response.status || 200, headers: { 'content-type': 'application/json' } });
  };
  let tokenizer = null;
  const tokenizerTask = config.tokenizerProbe ? (async () => {
    const bank = JSON.parse(await fs.readFile(new URL('../vendor/dubias/tokenizer_bank.json', import.meta.url)));
    const run = await probeTokenizer(api, bank, { url: requestUrl(api), signal, concurrency: api.parallel ? 4 : 1,
      transport: async (url, requestConfig, body, combined) => {
        const response = await send({ url, headers: fingerprintHeaders(requestConfig,url), body: browserBody(requestConfig, body) }, { signal: combined, protocol: api.format });
        return response instanceof Response ? response : new Response(JSON.stringify(response.data), { status: response.status || 200, headers: { 'content-type': 'application/json' } });
      }, onUpdate: run => emit({ type: 'tokenizer', run }) });
    tokenizer = run;
  })().catch(error => { tokenizer = { error: redact(error.message, config.key) }; }) : Promise.resolve();
  const run = async (challenge, index) => {
    started[index] = performance.now(); update(index, { state: 'waiting' });
    try {
      signal.throwIfAborted();
      const prompt = config.image ? await (await imageRenderer())(challenge.prompt) : challenge.prompt;
      // Alias models are encoded for the upstream while complete() validates a normal reference-compatible ID.
      const requestConfig = api.format === 'gemini' && api.model.includes('/') ? { ...api, model: 'gemini-probe' } : api;
      const output = await complete(requestConfig, prompt, '', signal, text => update(index,
        { state: 'receiving', text: text.slice(0, 20000), count: parseNumbers(text).length }), transportFor(challenge), api.relaxed ? challenge.expected_count : undefined);
      const count = parseNumbers(output.text).length;
      if (count < Math.max(80, Math.ceil(challenge.expected_count * .55))) throw new Error('有效数字不足');
      outputs[index] = { text: output.text, expected_count: challenge.expected_count };
      update(index, { state: output.capped || output.completion === 'truncated' ? 'truncated' : 'complete', count,
        text: output.text.slice(0, 20000), responseModel: output.responseModel, usage: output.usage, throughput: output.throughput,
        milliseconds: Math.round(performance.now() - started[index]) });
    } catch (error) {
      update(index, { state: signal.aborted ? 'cancelled' : 'failed', error: redact(error.message, config.key), status: error.httpStatus || error.status || null,
        milliseconds: Math.round(performance.now() - started[index]) });
    }
  };
  let accepted = 0, analysis = null;
  const buildResult = () => ({ version: 2, method: 'dubias-web', engine: '9db0f219503bbad738f98d26624992486e47108a', referenceBuiltAt: detector.builtAt,
    referenceCommit: '9db0f219503bbad738f98d26624992486e47108a', model: config.model, root: config.root, protocol: config.protocol,
    options: { stream: api.stream, parallel: api.parallel, relaxed: api.relaxed, effort: api.effort, serviceTier: api.serviceTier, tokenizerProbe: !!config.tokenizerProbe, image: !!config.image },
    completedAt: new Date().toISOString(), samples, analysis, tokenizer,
    error: accepted ? null : '没有有效数字样本，无法给出匹配排名。请查看每组请求状态。',
    disclaimer: '这是参考模型库内的统计匹配，无法据此确认模型身份。概率只适用于参考库内的候选模型。' });
  try {
    if (api.parallel) await Promise.all(challenges.map(run));
    else for (const [index, challenge] of challenges.entries()) { signal.throwIfAborted(); await run(challenge, index); }
    signal.throwIfAborted();
    accepted = outputs.filter(output => output.text).length;
    analysis = accepted ? detector.analyze(outputs) : null;
    if (config.tokenizerProbe) emit({ type: 'ranking', result: buildResult() });
    await tokenizerTask;
    signal.throwIfAborted();
    return buildResult();
  } finally { clearInterval(heartbeat); }

}

export function safeFingerprintSend({ allowedHosts, validateTarget, isPublicAddress, pinnedLookup, resolve = dns.lookup, connect = https.request, timeoutMs = 150000 }) {
  return async (request, { signal, onHeaders, onProgress, protocol = 'openai' }) => {
    const target = validateTarget(request.url, allowedHosts), started = performance.now();
    const deadline = AbortSignal.timeout(timeoutMs), combined = AbortSignal.any([signal, deadline]);
    const addresses = await withAbort(resolve(target.hostname, { all: true, verbatim: true }), combined);
    combined.throwIfAborted();
    if (!addresses.length || addresses.some(item => !isPublicAddress(item.address))) throw new Error('上游地址解析到不允许的网络');
    return new Promise((resolve, reject) => {
      const upstream = connect(target, { method: 'POST', headers: request.headers, servername: target.hostname,
        lookup: pinnedLookup(addresses), signal: combined }, response => {
        onHeaders?.();
        const chunks = []; let bytes = 0, errorTimer, isSSE = false, sseBuffer = '', text = '', finishReason = '', model = null, usage = null, sawSSEEvent = false;
        const decoder = new TextDecoder();
        let settled = false, lastProgressAt = -Infinity;
        const fail = error => { if (settled) return; settled = true; reject(error); };
        const succeed = value => { if (settled) return; settled = true; resolve(value); };
        const errorStatus = response.statusCode < 200 || response.statusCode >= 300;
        if (errorStatus) errorTimer = setTimeout(() => {
          const error = new Error(`上游返回 HTTP ${response.statusCode}，错误响应未及时结束`); error.status = response.statusCode;
          fail(error); upstream.destroy();
        }, 500);
        isSSE = !errorStatus && /text\/event-stream/i.test(String(response.headers['content-type'] || ''));
        const reportProgress = force => {
          const count = parseNumbers(text.replace(/\d+$/, '')).length;
          const now = performance.now();
          if (force || now - lastProgressAt >= 300) {
            lastProgressAt = now;
            onProgress?.({ count, milliseconds: Math.round(now - started) });
          }
        };
        const acceptFrame = frame => {
          const payload = frame.split(/\r\n|\r|\n/).filter(line => line.startsWith('data:'))
            .map(line => line.slice(5).replace(/^ /, '')).join('\n');
          if (!payload) return;
          sawSSEEvent = true;
          if (payload.trim() === '[DONE]') { finishReason ||= 'stop'; return; }
          let data;
          try { data = JSON.parse(payload); }
          catch { throw new Error('上游 SSE 响应包含无效 JSON'); }
          if (data?.error || data?.type === 'error') {
            const error = new Error(String(data.error?.message || data.message || data.error || '上游流式请求失败').slice(0, 1200));
            error.status = response.statusCode; throw error;
          }
          if (typeof data?.model === 'string') model = data.model;
          if (data?.usage) usage = data.usage;
          if (protocol === 'gemini') {
            if (typeof data?.modelVersion === 'string') model = data.modelVersion;
            if (data?.usageMetadata) usage = data.usageMetadata;
            const candidate = data?.candidates?.find(item => item?.index === 0) || data?.candidates?.[0];
            const parts = candidate?.content?.parts || [];
            const piece = parts.filter(part => !part.thought && typeof part.text === 'string').map(part => part.text).join('');
            if (piece) text = (text + piece).slice(0, 20000);
            if (candidate?.finishReason) finishReason = candidate.finishReason;
          } else {
            const choice = data?.choices?.find(item => item?.index === 0) || data?.choices?.[0];
            const delta = choice?.delta?.content;
            const piece = typeof delta === 'string' ? delta : Array.isArray(delta) ? delta.filter(part => part?.type === 'text').map(part => part.text || '').join('') : '';
            if (piece) text = (text + piece).slice(0, 20000);
            if (choice?.finish_reason) finishReason = choice.finish_reason;
          }
          reportProgress(false);
        };
        const readSSE = chunk => {
          sseBuffer += decoder.decode(chunk, { stream: true });
          let boundary;
          while ((boundary = /\r\n\r\n|\n\n|\r\r/.exec(sseBuffer))) {
            const frame = sseBuffer.slice(0, boundary.index);
            sseBuffer = sseBuffer.slice(boundary.index + boundary[0].length);
            acceptFrame(frame);
          }
        };
        response.on('data', chunk => {
          if (settled) return;
          bytes += chunk.length;
          if (bytes > 1024 * 1024) { fail(new Error('上游响应超过 1 MiB 限制')); upstream.destroy(); return; }
          if (isSSE) {
            try { readSSE(chunk); } catch (error) { fail(error); upstream.destroy(); }
          } else chunks.push(chunk);
        });
        response.on('close', () => clearTimeout(errorTimer));
        response.on('error', fail);
        response.on('end', () => {
          clearTimeout(errorTimer);
          if (settled) return;
          if (errorStatus) {
            let data;
            try { data = JSON.parse(Buffer.concat(chunks).toString('utf8')); } catch { data = null; }
            const error = new Error(`上游返回 HTTP ${response.statusCode} · ${String(data?.error?.message || data?.error || '请求被拒绝').slice(0, 1200)}`);
            error.status = response.statusCode; return fail(error);
          }
          if (isSSE) {
            try {
              sseBuffer += decoder.decode();
              if (sseBuffer.trim()) acceptFrame(sseBuffer);
            } catch (error) { return fail(error); }
            if (!sawSSEEvent) return fail(new Error('上游 SSE 响应没有采样数据'));
            if (!finishReason) return fail(new Error('上游 SSE 流在生成完成前结束'));
            reportProgress(true);
            const data = protocol === 'gemini'
              ? { candidates: [{ content: { parts: [{ text }] }, finishReason }], modelVersion: model, usageMetadata: usage }
              : { choices: [{ message: { content: text }, finish_reason: finishReason }], model, usage };
            return succeed({ data, status: response.statusCode, milliseconds: Math.round(performance.now() - started) });
          }
          let data;
          try { data = JSON.parse(Buffer.concat(chunks).toString('utf8')); }
          catch { const error = new Error(`上游返回 HTTP ${response.statusCode}，响应不是有效 JSON`); error.status = response.statusCode; return fail(error); }
          succeed({ data, status: response.statusCode, milliseconds: Math.round(performance.now() - started) });
        });
      });
      upstream.on('error', error => {
        if (deadline.aborted) { const timeout = new Error('单组请求超过 150 秒时限'); return reject(timeout); }
        reject(error);
      });
      upstream.end(JSON.stringify(request.body));
    });
  };
}

export function createFingerprintHandler(options) {
  const { allowedHosts, validateTarget, load = localDetector, send = safeUpstream({ ...options, timeoutMs: 250000 }) } = options;
  let running = false;
  return async (req, res) => {
    const json = (status, error) => { res.writeHead(status, { 'Content-Type': 'application/json; charset=utf-8', 'Cache-Control': 'no-store' }); res.end(JSON.stringify({ error })); };
    if (!allowedHosts.length) return json(403, '模型指纹检测需要启用服务端转发');
    const host = req.headers.host || '', origin = req.headers.origin;
    if (req.headers['sec-fetch-site'] !== 'same-origin' || ![`http://${host}`, `https://${host}`].includes(origin)
      || (allowedHosts.includes('*') && !/^127\.0\.0\.1:\d+$/.test(host))) return json(403, '指纹检测仅允许本页面调用');
    if (running) return json(409, '已有指纹检测正在运行，请稍后重试');
    let config;
    try {
      if (!/^application\/json(?:;|$)/i.test(req.headers['content-type'] || '')) throw new Error('请使用 JSON 请求');
      let size = 0; const chunks = [];
      for await (const chunk of req) { size += chunk.length; if (size > 16384) throw new Error('请求过大'); chunks.push(chunk); }
      const body = JSON.parse(Buffer.concat(chunks).toString('utf8'));
      if (!['openai', 'gemini', 'responses', 'anthropic'].includes(body.protocol) || typeof body.key !== 'string' || !body.key.trim() || body.key.length > 4096
        || typeof body.model !== 'string' || !body.model.trim() || body.model.length > 512 || typeof body.root !== 'string') throw new Error('地址、密钥、模型或协议无效');
      config = { root: body.root.replace(/\/+$/, '').replace(/\/v1(?:beta)?$/, ''), key: body.key.trim(), model: body.model.trim(), protocol: body.protocol, stream: body.stream !== false, parallel: body.parallel !== false, relaxed: body.relaxed !== false,
        effort: typeof body.effort === 'string' ? body.effort.slice(0, 30) : '', serviceTier: ['default', 'fast', 'flex', 'ultrafast'].includes(body.serviceTier) ? body.serviceTier : 'default',
        tokenizerProbe: body.tokenizerProbe === true, image: body.image === true };
      validateTarget(fingerprintRequest(config, { prompt: 'validation' }).url, allowedHosts);
    } catch (error) { return json(400, '无法开始检测 · ' + (error instanceof SyntaxError ? '请求 JSON 无效' : error.message)); }
    running = true;
    const controller = new AbortController(), timeout = setTimeout(() => controller.abort(new Error('指纹检测已超过总时限')), 900000);
    req.on('aborted', () => controller.abort());
    res.on('close', () => { if (!res.writableFinished) controller.abort(); });
    res.writeHead(200, { 'Content-Type': 'application/x-ndjson; charset=utf-8', 'Cache-Control': 'no-store', 'X-Accel-Buffering': 'no', 'X-Content-Type-Options': 'nosniff' });
    const emit = event => {
      if (!res.destroyed) res.write(JSON.stringify(event, (_name, value) => typeof value === 'string' ? value.split(config.key).join('[密钥已隐藏]') : value) + '\n');
    };
    try {
      emit({ type: 'loading', message: '正在加载本地参考模型库，不向检测网站发送密钥。' });
      const detector = await withAbort(load(), controller.signal);
      controller.signal.throwIfAborted();
      emit({ type: 'ready', referenceBuiltAt: detector.builtAt });
      const result = await collectFingerprint(config, { detector, send, emit, signal: controller.signal });
      emit({ type: 'result', result });
    } catch (error) { emit({ type: 'error', error: controller.signal.aborted ? '检测已停止或超过总时限。已发送的请求可能仍由上游计费。' : redact(error.message, config.key) }); }
    finally { clearTimeout(timeout); running = false; res.end(); }
  };
}
