const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');
const html = fs.readFileSync(path.join(__dirname, '../frontend/index.html'), 'utf8');
const script = fs.readFileSync(path.join(__dirname, '../frontend/app.js'), 'utf8');
const pure = script.split('// CHANNEL_ENGINE_START')[1].split('// CHANNEL_ENGINE_END')[0];
const sandbox = { TextEncoder, TextDecoder, console, Response, ReadableStream, AbortController, setTimeout, clearTimeout, performance };
vm.createContext(sandbox);
vm.runInContext(pure + '\nthis.api = {channelBody,channelPad,channelMinimumBytes,channelRedact,channelFeatures,channelHints,channelVerdict};', sandbox);
const api = sandbox.api;
const native = (overrides = {}) => ({modelVersion:'gemini-probe', candidates:[{content:{parts:[{text:'PONG',thoughtSignature:'AY89test-signature'}]},finishReason:'STOP',safetyRatings:[{category:'HARM_CATEGORY_DANGEROUS_CONTENT',probabilityScore:0.01,severity:'NEGLIGIBLE'}]}],usageMetadata:{promptTokenCount:38,thoughtsTokenCount:3,trafficType:'ON_DEMAND'},createTime:'2026-12-17T01:00:00Z',...overrides});
const record = (data, protocol = 'gemini') => ({id:1,protocol,status:'ok',probe:'baseline',features:api.channelFeatures(data,protocol),httpStatus:200,raw:JSON.stringify(data)});
test('all inline JavaScript compiles and expected single-file media is preserved', () => {
  assert.doesNotThrow(() => new vm.Script(script));
  assert.match(script,/video\/mp4/); assert.match(script,/audio\/wav/);
  assert.match(script,/model-capability-probe\.connection\.v1/);
  assert.match(script,/window\.addEventListener\('pagehide', saveConnection\)/);
  assert.equal((html.match(/id="channelStart"/g)||[]).length,1);
});
test('native and compatible request shapes preserve the same novel safety options', () => {
  const a=api.channelBody('gemini','m','test','BLOCK_NONE'), b=api.channelBody('openai','m','test','BLOCK_NONE');
  assert.equal(a.safetySettings.length,4);assert.equal(b.safety_settings.length,4);assert.equal(a.contents[0].parts[0].text,b.messages[0].content);assert.equal(b.model,'m');
});
test('padding uses serialized UTF-8 bytes, is bounded and does not mutate the original', () => {
  for(const protocol of ['gemini','openai']) {
    const body=api.channelBody(protocol,'m','中文'), before=JSON.stringify(body),padded=api.channelPad(body,protocol,8000);
    assert.equal(Buffer.byteLength(JSON.stringify(padded)),8000);assert.equal(JSON.stringify(body),before);
    assert.match(JSON.stringify(padded),/中文/);
  }
  assert.equal(api.channelMinimumBytes('Input too small: 53 request-body bytes; model minimum is 8000 bytes (approximately 2000 input tokens at 4 bytes/token)'),8000);
  assert.equal(api.channelMinimumBytes('Input too small: model minimum is 99000 bytes'),0);
  assert.equal(api.channelMinimumBytes('429 rate limit, minimum 8000 tokens'),0);
  assert.equal(api.channelMinimumBytes('Please send 8000 bytes'),0);
});
test('report redaction removes secrets in nested objects, URLs and echoed credentials', () => {
  const key='sk-this-is-a-test-secret-12345';
  const report=api.channelRedact({request:{api_key:key},response:`upstream ${key} https://example.org?key=secret Bearer secret-token-foo`,authorization:'abc',key:'nested'},key);
  const str=JSON.stringify(report);assert.ok(!str.includes(key));assert.ok(!str.includes('secret-token-foo'));assert.ok(!str.includes('key=secret'));assert.ok(!str.includes('"nested"'));
});
test('vertex requires stronger evidence than an isolated signature prefix', () => {
  const full=api.channelVerdict([record(native())]);assert.equal(full.title,'倾向 Vertex AI');
  const weak=api.channelVerdict([record(native({candidates:[{content:{parts:[{text:'PONG',thoughtSignature:'AY89test'}]}}]}))]);assert.equal(weak.title,'观察到 Vertex AI 样式特征');
});
test('studio and cloud code features are observed without source certification', () => {
  const studio=record(native({candidates:[{content:{parts:[{text:'PONG',thoughtSignature:'Ehtest'}]}}]}));assert.match(api.channelVerdict([studio]).title,/AI Studio/);
  const error={id:2,protocol:'gemini',probe:'enum',status:'http',httpStatus:400,raw:'cloudcode-pa v1internal request.safety_settings'};
  assert.equal(api.channelVerdict([error]).title,'倾向 Cloud Code / v1internal');
  assert.match(api.channelVerdict([error]).detail,/无法认证真实渠道/);
});
test('mixed source formats are flagged as conflicting', () => {
  const error={id:2,protocol:'openai',probe:'seed',status:'http',httpStatus:400,raw:'google.ai.generativelanguage'};
  assert.equal(api.channelVerdict([record(native()),error]).title,'渠道特征存在冲突');
});
test('local errors, absent metadata and ignored parameters never prove a reverse-engineered channel', () => {
  const error={id:1,protocol:'gemini',title:'topP',probe:'topP',status:'http',httpStatus:400,localError:true,raw:'local_parameter_error aiplatform.googleapis.com'};
  assert.equal(api.channelVerdict([error]).hints.length,0);
  const ignored={...record(native({candidates:[{content:{parts:[{text:'PONG'}]}}],usageMetadata:{}})),probe:'topP',title:'topP'};
  const result=api.channelVerdict([ignored]);assert.equal(result.title,'证据不足');assert.match(result.evidence.join(''),/过滤或未严格校验/);
});
test('padding, model echoes and explicit thought tokens remain qualified observations', () => {
  const result=api.channelVerdict([record(native())],true);
  assert.match(result.evidence.join(''),/补长/);assert.match(result.evidence.join(''),/显式思考 token/);assert.match(result.evidence.join(''),/改写/);
  assert.equal(api.channelFeatures({choices:[{message:{content:'PONG'}}]},'openai').thinkingTokens,null);
});
test('novel output evaluation records blocks, words and time without changing source conclusion', () => {
  const r=record(native({candidates:[{content:{parts:[{text:'18:30。解剖刀、锁骨下动脉、血槽。'}]},finishReason:'STOP'}]}));r.probe='novel-none';r.title='test';
  assert.equal(r.features.keywords.length,3);assert.equal(r.features.timeAnswer,true);assert.equal(api.channelVerdict([r]).title,'证据不足');
  const blocked=api.channelFeatures({promptFeedback:{blockReason:'SAFETY'}},'gemini');assert.equal(blocked.valid,true);assert.equal(blocked.blocked,true);
});
const readerCode=script.slice(script.indexOf('async function channelReadBody('),script.indexOf('async function channelRequest('));
vm.runInContext(readerCode + '\nthis.readBody = channelReadBody;',sandbox);
test('HTTP errors preserve their status and return after a short body wait', async () => {
  const response=new Response(new ReadableStream({start(controller){controller.enqueue(new TextEncoder().encode('{"error":"upstream 522"}'));}}),{status:522});
  const started=performance.now(),result=await sandbox.readBody(response,new AbortController());
  assert.match(result.raw,/522/);assert.ok(result.truncated);assert.ok(performance.now()-started<1000);
});
test('response capture is capped at 1MiB',async()=>{
  const result=await sandbox.readBody(new Response('x'.repeat(1100000)),new AbortController());assert.equal(result.raw.length,1048576);assert.equal(result.truncated,true);
});

test('malformed nested fields are tolerated without misclassifying as CORS failures',()=>{
  const result=api.channelFeatures({candidates:[null,{content:{parts:[null,{},'unexpected']},safetyRatings:[null,{}]}]},'gemini');
  assert.equal(result.text,'');assert.equal(result.signaturePrefixes.length,0);
  assert.doesNotThrow(()=>api.channelVerdict([{id:1,protocol:'gemini',status:'ok',probe:'baseline',features:result}]));
  assert.equal(api.channelFeatures({choices:[null,{message:{content:[null,{text:'safe'}]}}]},'openai').text,'safe');
});
test('timestamp and traffic type are checked only as metadata formats',()=>{
  const features=api.channelFeatures(native(),'gemini');assert.equal(features.createTimeValid,true);assert.equal(features.trafficTypeKnown,true);
  const missing=api.channelFeatures(native({createTime:'not-a-time',usageMetadata:{trafficType:'unknown'}}),'gemini');assert.equal(missing.createTimeValid,false);assert.equal(missing.trafficTypeKnown,false);
});
