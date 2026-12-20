// MIT licensed Dubias. See LICENSE and provenance.json in this directory.
import { completionBody, completionHeaders, COMPLETION_TIMEOUT_MS, isOpenCodeUrl, openCodeSessionId } from './completion-request.mjs';
import { readCompletion } from './completion.mjs';
import { parseNumbers } from './fingerprint-core.mjs';
import { throughputMeter } from './throughput.mjs';
import { geminiEndpoint, geminiMethod, isLocalApiUrl } from './api-url.mjs';
export const coded = (message, code, extra) => Object.assign(new Error(message), { code }, extra);
export const directTransport = (url, config, body, signal) => {
    const headers = completionHeaders(config, config.apiKey, config.format === 'gemini' ? config.stream ?? true : Boolean(body.stream));
    if (config.format === 'responses' && url === 'https://openrouter.ai/api/v1/responses') {
        headers['X-OpenRouter-Metadata'] = 'enabled';
    }
    if (isOpenCodeUrl(url))
        headers['x-opencode-session'] = openCodeSessionId();
    return fetch(url, { method: 'POST', headers, body: JSON.stringify(body), signal, redirect: 'error' });
};
export function endpoint(config) {
    let u;
    try {
        u = new URL(config.baseUrl);
    }
    catch {
        throw coded('请输入有效的 Base URL', 'invalid_base_url');
    }
    if (!(u.protocol === 'https:' || (u.protocol === 'http:' && isLocalApiUrl(u))) || u.username || u.password || u.hash)
        throw coded('Base URL 格式不正确', 'invalid_base_url');
    if (config.format === 'gemini') {
        try {
            return geminiEndpoint(u, config.model, config.stream);
        }
        catch (error) {
            throw coded(error.message, 'invalid_base_url');
        }
    }
    if (u.search || geminiMethod.test(u.pathname.replace(/\/+$/, '')))
        throw coded('Base URL 格式不正确', 'invalid_base_url');
    const base = u.href.replace(/\/$/, '');
    if (config.format === 'responses')
        return base.endsWith('/responses') ? base : base + (base.endsWith('/v1') ? '/responses' : '/v1/responses');
    if (config.format === 'anthropic')
        return base.endsWith('/messages') ? base : base + (base.endsWith('/v1') ? '/messages' : '/v1/messages');
    return base.endsWith('/chat/completions') ? base : base + (base.endsWith('/v1') ? '/chat/completions' : '/v1/chat/completions');
}
export async function complete(config, prompt, system = '', signal, onText, transport = directTransport, maxNumbers) {
    const body = completionBody(config, prompt, system);
    // Chat Completions streams report usage only on request; usage gives exact output speed.
    if (config.format === 'openai' && body.stream)
        body.stream_options = { include_usage: true };
    const timeout = AbortSignal.timeout(COMPLETION_TIMEOUT_MS), combined = signal ? AbortSignal.any([signal, timeout]) : timeout;
    const meter = throughputMeter();
    try {
        const response = await transport(endpoint(config), config, body, combined);
        const streamed = response.headers.get('content-type')?.includes('text/event-stream');
        const result = await readCompletion(response, config.format, onText, undefined, maxNumbers, streamed ? meter : undefined);
        return { ...result, throughput: streamed ? meter.result(result.usage) : undefined };
    }
    catch (error) {
        if (signal?.aborted)
            throw coded('已取消请求', 'aborted');
        if (timeout.aborted)
            throw coded('上游请求超时，请重试', 'timeout');
        if (error instanceof TypeError)
            throw coded('API 连接失败，请检查地址和网络', 'network');
        if (error instanceof Error) {
            const e = error;
            e.message = e.message.replaceAll(config.apiKey, '[REDACTED]');
            throw e;
        }
        throw coded('调用失败', 'network');
    }
}
/** `renderPrompt` turns on image mode: each challenge is sent as that picture of its prompt. */
export async function testApi(config, challenges, onProgress, signal, transport = directTransport, renderPrompt) {
    const outputs = challenges.map(c => ({ text: '', expected_count: c.expected_count })), errors = [];
    const states = challenges.map(() => ({ text: '', status: '等待发送', state: 'pending' }));
    let accepted = 0, completed = 0;
    const report = (message, i) => { if (!signal?.aborted)
        onProgress({ completed, total: challenges.length, accepted, message, challengeIndex: i, challenges: states.map(s => ({ ...s })), outputs: outputs.map(o => ({ ...o })) }); };
    const run = async (i) => {
        signal?.throwIfAborted();
        states[i] = { ...states[i], status: '正在请求', state: 'requesting' };
        report(`正在请求挑战 ${i + 1}`, i);
        try {
            const prompt = renderPrompt ? await renderPrompt(challenges[i].prompt) : challenges[i].prompt;
            const r = await complete(config, prompt, '', signal, text => { states[i] = { text, status: '正在接收输出', state: 'streaming' }; report(config.parallel ? '三个挑战并行处理中' : `挑战 ${i + 1} 正在接收输出`, i); }, transport, config.relaxed ? challenges[i].expected_count : undefined);
            states[i].text = r.text;
            states[i].throughput = r.throughput;
            if (parseNumbers(r.text).length < Math.max(80, Math.ceil(challenges[i].expected_count * .55)))
                throw coded('有效数字不足', 'insufficient_numbers');
            outputs[i] = { text: r.text, expected_count: challenges[i].expected_count };
            accepted++;
            states[i] = { ...states[i], status: r.capped ? 'capped' : 'done', state: r.capped ? 'capped' : 'done' };
        }
        catch (error) {
            if (signal?.aborted)
                throw coded('已取消请求', 'aborted');
            const e = error, message = e instanceof Error ? e.message : '请求失败';
            errors.push(message);
            states[i] = { ...states[i], status: `未采用：${message}`, state: 'rejected', error: message, errorCode: e?.code, httpStatus: e?.httpStatus };
        }
        completed++;
        report(errors.length ? `已完成 ${completed} 次，${errors.length} 次未采用：${errors.at(-1)}` : `已完成 ${completed} 次请求`, i);
    };
    if (config.parallel) {
        const results = await Promise.allSettled(challenges.map((_, i) => run(i)));
        const failed = results.find(r => r.status === 'rejected');
        if (failed?.status === 'rejected')
            throw failed.reason;
    }
    else {
        for (let i = 0; i < challenges.length; i++)
            await run(i);
    }
    if (!accepted) {
        const first = states.find(s => s.state === 'rejected');
        throw coded(errors[0] || '没有获得有效输出', first?.errorCode || 'no_output', { httpStatus: first?.httpStatus });
    }
    return outputs;
}
