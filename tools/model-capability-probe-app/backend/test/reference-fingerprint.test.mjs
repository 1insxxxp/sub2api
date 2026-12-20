import test from 'node:test';
import assert from 'node:assert/strict';
import { fingerprintRequest, collectFingerprint, localDetector } from '../fingerprint.mjs';
import { testApi, endpoint } from '../../vendor/dubias/detection.mjs';
import { completionBody, completionHeaders } from '../../vendor/dubias/completion-request.mjs';
import { parseNumbers } from '../../vendor/dubias/fingerprint-core.mjs';

const numbers = n => Array.from({ length: n }, (_, i) => String((i * 37 + 13) % 355 + 1)).join(', ');
const config = { root: 'https://upstream.example', key: 'test-only-key', model: 'gemini-probe', protocol: 'openai' };
const reference = config => ({ baseUrl: config.root + (config.protocol === 'gemini' ? '/v1beta' : '/v1'),
  apiKey: config.key, model: config.model, format: config.protocol, effort: config.effort || '', serviceTier: config.serviceTier || 'default', stream: config.stream !== false, parallel: config.parallel !== false, relaxed: config.relaxed !== false });

for (const protocol of ['openai', 'responses', 'anthropic', 'gemini']) {
  test(`reference request parity for ${protocol}, stream, effort and tier`, () => {
    for (const stream of [true, false]) for (const effort of ['', 'high', 'none']) for (const serviceTier of ['default', 'fast']) {
      const settings = { ...config, protocol, stream, effort, serviceTier }, api = reference(settings);
      const expected = completionBody(api, 'challenge');
      if (protocol === 'openai') { delete expected.max_tokens; if (stream) expected.stream_options = { include_usage: true }; }
      if (protocol === 'responses') delete expected.max_output_tokens;
      const actual = fingerprintRequest(settings, { prompt: 'challenge' });
      assert.deepEqual(actual, { url: endpoint(api), headers: { ...completionHeaders(api, api.apiKey, stream), ...(protocol === 'anthropic' ? {'anthropic-dangerous-direct-browser-access':'true'} : {}) }, body: expected });
    }
  });
}

test('55% boundary, rejection and output positions match the reference web collector', async () => {
  const challenges = [0, 1, 2].map(i => ({ prompt: 'challenge ' + i, expected_count: 300 }));
  const response = index => new Response(JSON.stringify({ choices: [{ message: { content: numbers([165, 164, 300][index]) }, finish_reason: 'stop' }] }), { headers: { 'content-type': 'application/json' } });
  let calls = 0;
  const expected = await testApi(reference(config), challenges, () => {}, new AbortController().signal, async () => response(calls++));
  let scored;
  const actual = await collectFingerprint(config, { challenges, signal: new AbortController().signal, emit() {},
    detector: { builtAt: 'test', analyze(outputs) { scored = outputs; return { decision: 'partial' }; } },
    send: async (_request, { challenge }) => response(challenges.indexOf(challenge)) });
  assert.deepEqual(scored, expected);
  assert.deepEqual(actual.samples.map(s => s.state), ['complete', 'failed', 'complete']);
});

test('relaxed SSE stops at complete integer boundaries and matches reference outputs', async () => {
  const challenge = { prompt: 'numbers', expected_count: 100 };
  const frames = [numbers(100) + ', ', '355, '.repeat(30)];
  const response = () => new Response(frames.map(content => 'data: ' + JSON.stringify({ choices: [{ delta: { content } }] }) + '\n\n').join('') + 'data: [DONE]\n\n', { headers: { 'content-type': 'text/event-stream' } });
  const expected = await testApi(reference(config), [challenge], () => {}, new AbortController().signal, async () => response());
  let scored;
  const actual = await collectFingerprint(config, { challenges: [challenge], signal: new AbortController().signal, emit() {},
    detector: { builtAt: 'test', analyze(outputs) { scored = outputs; return { decision: 'partial' }; } }, send: async () => response() });
  assert.deepEqual(scored, expected);
  assert.equal(actual.samples[0].state, 'truncated');
  assert.equal(parseNumbers(scored[0].text).length, 100);
});

test('serial mode has a single request in flight and preserves failed positions', async () => {
  let active = 0, peak = 0;
  await collectFingerprint({ ...config, parallel: false }, { challenges: [0, 1, 2].map(i => ({ prompt: '' + i, expected_count: 100 })),
    signal: new AbortController().signal, emit() {}, detector: { analyze() { return {}; } },
    send: async () => { peak = Math.max(peak, ++active); await new Promise(resolve => setTimeout(resolve, 5)); active--; return new Response(JSON.stringify({ choices: [{ message: { content: numbers(100) }, finish_reason: 'stop' }] }), { headers: { 'content-type': 'application/json' } }); } });
  assert.equal(peak, 1);
});

test('web scorer preserves partial sample diagnostics with the pinned detector', async () => {
  const detector = await localDetector();
  const analysis = detector.analyze([{ text: numbers(165), expected_count: 300 }, { text: '', expected_count: 300 }, { text: '', expected_count: 300 }]);
  assert.equal(analysis.used_outputs, 1);
  assert.equal(analysis.diagnostics.length, 3);
});

test('provider-specific headers retain reference OpenCode and OpenRouter behavior', async () => {
  const {fingerprintHeaders} = await import('../fingerprint.mjs');
  assert.match(fingerprintHeaders({format:'openai',apiKey:'fixture-key',stream:true},'https://opencode.ai/zen/v1/chat/completions')['x-opencode-session'],/^ses_[a-f0-9-]+$/);
  assert.equal(fingerprintHeaders({format:'responses',apiKey:'fixture-key',stream:true},'https://openrouter.ai/api/v1/responses')['X-OpenRouter-Metadata'],'enabled');
  assert.equal(fingerprintHeaders({format:'anthropic',apiKey:'fixture-key',stream:true},'https://fixture.example/v1/messages')['anthropic-dangerous-direct-browser-access'],'true');
});

test('image challenges use the original renderer and correct multimodal fields for each protocol', async () => {
  for (const protocol of ['openai','responses','anthropic','gemini']) {
    let sent;
    const response = protocol === 'anthropic' ? {content:[{type:'text',text:numbers(100)}],stop_reason:'end_turn'} : protocol === 'responses' ? {status:'completed',output:[{type:'message',content:[{type:'output_text',text:numbers(100)}]}]} : protocol === 'gemini' ? {candidates:[{content:{parts:[{text:numbers(100)}]},finishReason:'STOP'}]} : {choices:[{message:{content:numbers(100)},finish_reason:'stop'}]};
    const result = await collectFingerprint({...config,protocol,stream:false,image:true}, {challenges:[{prompt:'Output 100 integers from 1 to 355.',expected_count:100}],signal:new AbortController().signal,emit(){},detector:{analyze(){return {};}},send:async request=>{sent=request;return new Response(JSON.stringify(response),{headers:{'content-type':'application/json'}});}});
    assert.equal(result.samples[0].state,'complete',protocol);
    const body = JSON.stringify(sent.body);
    assert.match(body,/image\/png/);
    assert.match(body,/iVBORw0KGgo/);
    assert.ok(!body.includes('Output 100 integers from 1 to 355.'));
  }
});

test('optional tokenizer probes preserve fingerprint scoring and report ranking before completion', async () => {
  const events=[]; let tokenRequests=0,scored=0;
  const result = await collectFingerprint({...config,tokenizerProbe:true}, {challenges:[{prompt:'numbers',expected_count:100}],signal:new AbortController().signal,emit:event=>events.push(event),detector:{analyze(){scored++;return {prediction_name:'fixture'};}},send:async(_request,{challenge})=>{
    if(!challenge){tokenRequests++;await new Promise(resolve=>setTimeout(resolve,2));}
    return new Response(JSON.stringify({choices:[{message:{content:challenge?numbers(100):'OK'},finish_reason:'stop'}],usage:{prompt_tokens:35}}),{headers:{'content-type':'application/json'}});
  }});
  assert.equal(scored,1);assert.ok(tokenRequests>=2);assert.ok(result.tokenizer.steps.length>=2);
  const ranking=events.findIndex(event=>event.type==='ranking');
  assert.ok(ranking>=0);assert.ok(events.slice(ranking+1).some(event=>event.type==='tokenizer'));
  assert.equal(result.analysis.prediction_name,'fixture');
});
