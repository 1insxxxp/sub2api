import test from 'node:test';
import assert from 'node:assert/strict';
import { EventEmitter } from 'node:events';
import { PassThrough } from 'node:stream';
import { safeUpstream } from '../upstream.mjs';
import { validateTarget,isPublicAddress,pinnedLookup } from '../server.mjs';
const base = {allowedHosts:['fixture.example'],validateTarget,isPublicAddress,pinnedLookup,resolve:async () => [{address:'8.8.8.8',family:4}]};
const request = {url:'https://fixture.example/v1/chat/completions',headers:{Authorization:'Bearer fixture-key'},body:{model:'fixture'}};
function mockConnect(reply) {
  return (target, options, callback) => {
    const upstream = new EventEmitter();
    upstream.destroy = () => {};
    upstream.end = body => queueMicrotask(() => {
      const response = new PassThrough(); response.statusCode = reply.status || 200; response.headers = reply.headers || {'content-type':'application/json'};
      options.signal.addEventListener('abort',() => { const error=options.signal.reason; response.destroy(error); upstream.emit('error',error); },{once:true});
      callback(response); reply.write(response,{target,options,body,upstream});
    });
    return upstream;
  };
}
test('streaming transport pins DNS and forwards credentials only to the validated destination', async () => {
  const send = safeUpstream({...base,connect:mockConnect({headers:{'content-type':'text/event-stream'},write(response,{options,body}){
    options.lookup('fixture.example',{},(_error,address)=>assert.equal(address,'8.8.8.8'));
    assert.equal(options.headers.Authorization,'Bearer fixture-key'); assert.deepEqual(JSON.parse(body),request.body);
    response.write('data: one\n\n'); setTimeout(()=>response.end('data: two\n\n'),5);
  }})});
  const response = await send(request);
  assert.equal(response.headers.get('content-type'),'text/event-stream');
  assert.equal(await response.text(),'data: one\n\ndata: two\n\n');
});
test('streaming transport rejects private DNS, mixed public/private answers and redirects', async () => {
  for(const addresses of [[{address:'127.0.0.1',family:4}],[{address:'8.8.8.8',family:4},{address:'10.0.0.1',family:4}]]) {
    await assert.rejects(safeUpstream({...base,resolve:async()=>addresses})(request),/不允许的网络/);
  }
  await assert.rejects(safeUpstream({...base,connect:mockConnect({status:302,write:r=>r.end()})})(request),/重定向被拒绝/);
});
test('non-2xx response finishes promptly even when its body stays open', async () => {
  const started = performance.now();
  const send = safeUpstream({...base,connect:mockConnect({status:522,write:r=>r.write('upstream timed out')})});
  const response = await send(request);
  assert.equal(response.status,522);assert.match(await response.text(),/upstream timed out/);assert.ok(performance.now()-started<1200);
});
test('response size and cancellation remain enforced after headers', async () => {
  const send = safeUpstream({...base,maximumBytes:8,connect:mockConnect({write:r=>r.end('a very long response')})});
  await assert.rejects((await send(request)).text(),/大小限制/);
  const controller = new AbortController();
  const pending = safeUpstream({...base,resolve:()=>new Promise(()=>{})})(request,{signal:controller.signal});
  controller.abort(new Error('test cancellation'));
  await assert.rejects(pending,/test cancellation/);
});
