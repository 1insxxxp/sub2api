// MIT licensed Dubias. See LICENSE and provenance.json in this directory.
/** Deadline of one upstream request. The proxy in `worker/main.js` must stay self-contained, so it repeats the value. */
export const COMPLETION_TIMEOUT_MS = 250000;
/** Service tiers from slowest to fastest. `default` sends no tier field. */
export const SERVICE_TIERS = ['flex', 'default', 'fast', 'ultrafast'];
export const isServiceTier = (value) => SERVICE_TIERS.includes(value);
/** Messages carries the tier in Anthropic's `speed` field; Chat Completions and Responses use OpenAI's `service_tier`. */
export const serviceTierField = (format) => format === 'anthropic' ? 'speed' : 'service_tier';
/** The Anthropic API reads `speed` only with this beta header. The proxy in `worker/main.js` repeats the value. */
export const SPEED_BETA = 'fast-mode-2026-02-01';
/** Whether the request body carries `speed`, which needs the SPEED_BETA header. */
export const sendsSpeed = (config) => config.format === 'anthropic' && config.serviceTier !== undefined && config.serviceTier !== 'default';
/** OpenCode Zen/Go rejects requests without an `x-opencode-session` header. The proxy in `worker/main.js` repeats this check. */
export function isOpenCodeUrl(url) {
    try {
        return new URL(url).hostname === 'opencode.ai';
    }
    catch {
        return false;
    }
}
export const openCodeSessionId = () => `ses_${crypto.randomUUID()}`;
export function completionHeaders(config, apiKey, stream) {
    const headers = { 'Content-Type': 'application/json', Accept: stream ? 'text/event-stream' : 'application/json' };
    if (config.format === 'anthropic') {
        headers['x-api-key'] = apiKey;
        headers['anthropic-version'] = '2023-06-01';
        if (sendsSpeed(config))
            headers['anthropic-beta'] = SPEED_BETA;
    }
    else if (config.format === 'gemini')
        headers['x-goog-api-key'] = apiKey;
    else
        headers.Authorization = `Bearer ${apiKey}`;
    return headers;
}
/** The image goes before the text, as Anthropic recommends. */
function userContent(format, prompt) {
    if (typeof prompt === 'string')
        return prompt;
    const text = { type: format === 'responses' ? 'input_text' : 'text', text: prompt.text };
    if (format === 'anthropic')
        return [{ type: 'image', source: { type: 'base64', media_type: 'image/png', data: prompt.png } }, text];
    const url = `data:image/png;base64,${prompt.png}`;
    // The Responses schema marks `detail` as required; `auto` is what clients send by default.
    return [format === 'responses' ? { type: 'input_image', image_url: url, detail: 'auto' } : { type: 'image_url', image_url: { url } }, text];
}
export function completionBody(config, prompt, system = '') {
    if (config.format === 'gemini') {
        const parts = typeof prompt === 'string' ? [{ text: prompt }]
            : [{ inlineData: { mimeType: 'image/png', data: prompt.png } }, { text: prompt.text }];
        const body = { contents: [{ role: 'user', parts }] };
        if (system)
            body.systemInstruction = { parts: [{ text: system }] };
        const effort = config.effort.trim().toLowerCase();
        if (effort && effort !== 'default') {
            const budget = effort === 'none' ? 0 : /^(-1|\d+)$/.test(effort) ? Number(effort) : undefined;
            if (budget === undefined ? !['minimal', 'low', 'medium', 'high', 'xhigh'].includes(effort) : budget > 2_147_483_647) {
                throw new Error('Use a Gemini thinking level (minimal, low, medium, high, xhigh) or a numeric thinking budget.');
            }
            body.generationConfig = { thinkingConfig: budget === undefined ? { thinkingLevel: effort.toUpperCase() } : { thinkingBudget: budget } };
        }
        if (config.serviceTier === 'ultrafast')
            throw new Error('Gemini API service tiers are default, flex, and priority (fast).');
        if (config.serviceTier === 'flex' || config.serviceTier === 'fast') {
            body.service_tier = config.serviceTier === 'fast' ? 'priority' : 'flex';
        }
        return body;
    }
    const messages = [{ role: 'user', content: userContent(config.format, prompt) }];
    let body = { model: config.model, messages, max_tokens: 8192, stream: config.stream ?? true };
    if (config.format === 'anthropic') {
        if (system)
            body.system = system;
        if (config.effort === 'none')
            body.thinking = { type: 'disabled' };
        else if (config.effort && config.effort !== 'default') {
            body.thinking = { type: 'adaptive' };
            body.output_config = { effort: config.effort };
        }
    }
    else if (config.format === 'responses') {
        body = { model: config.model, input: messages, max_output_tokens: 8192, stream: config.stream ?? true, store: false };
        if (system)
            body.instructions = system;
        if (config.effort && config.effort !== 'default')
            body.reasoning = { effort: config.effort };
    }
    else {
        if (system)
            messages.unshift({ role: 'system', content: system });
        if (/^openpangu-/i.test(config.model) && config.effort === 'none')
            body.chat_template_kwargs = { thinking: false };
        else if (config.effort && config.effort !== 'default')
            body.reasoning_effort = config.effort;
    }
    if (config.serviceTier && config.serviceTier !== 'default')
        body[serviceTierField(config.format)] = config.serviceTier;
    return body;
}
