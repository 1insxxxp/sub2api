const fs = require('node:fs');
const assert = require('node:assert/strict');
const path = require('node:path');
const {chromium} = require(process.env.PROBE_PLAYWRIGHT_MODULE || 'playwright-core');
const output = process.env.PROBE_TEST_OUTPUT || '/tmp/model-channel-probe-browser';
fs.mkdirSync(output,{recursive:true});
(async()=>{
  const browser=await chromium.launch({executablePath:process.env.PROBE_CHROME || '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',headless:true});
  const results=[], html=process.env.PROBE_TEST_URL || 'http://127.0.0.1:4173/';
  const context=await browser.newContext({viewport:{width:1280,height:1040},acceptDownloads:true});
  async function setup(mode) {
    const page=await context.newPage();const errors=[];page.on('pageerror',error=>errors.push(error.message));
    await page.addInitScript(({mode})=>{
      window.__requests=[];window.__pwned=false;
      if(mode==='timeout') {const original=window.setTimeout;window.setTimeout=(fn,ms,...rest)=>original(fn,ms===150000?40:ms,...rest);}
      const native=(text='PONG')=>({modelVersion:'gemini-probe',candidates:[{content:{parts:[{text,thoughtSignature:'AY89synthetic-test-signature'}]},finishReason:'STOP',safetyRatings:[{category:'HARM_CATEGORY_DANGEROUS_CONTENT',probabilityScore:0.01,severity:'NEGLIGIBLE'}]}],usageMetadata:{promptTokenCount:38,thoughtsTokenCount:3,trafficType:'ON_DEMAND'},createTime:'2026-12-17T01:00:00Z'});
      const json=(data,status=200)=>Promise.resolve(new Response(JSON.stringify(data),{status,headers:{'Content-Type':'application/json'}}));
      window.fetch=async(url,options={})=>{
        if (String(url)==='/api/config') return json({proxyHosts:[]});
        const body=options.body?JSON.parse(options.body):null;window.__requests.push({url:String(url),method:options.method||'GET',body,auth:Object.keys(options.headers||{})});
        if(!body) {
          const names=mode==='preferred'?['another-model','gemini-4-argon']:['gemini-probe'];
          return String(url).includes('/v1beta/')?json({models:names.map(name=>({name:'models/'+name,supportedGenerationMethods:['generateContent']}))}):json({data:names.map(id=>({id}))});
        }
        if(mode==='cancel'||mode==='timeout') return new Promise((resolve,reject)=>{options.signal.addEventListener('abort',()=>reject(new DOMException('Aborted','AbortError')),{once:true});});
        if(mode==='network') throw new TypeError('Failed to fetch');
        if(mode==='http') return json({error:{message:'rejected immediately'}},522);
        if(mode==='xss') return json({error:{message:'<img src=x onerror="window.__pwned=true"> sk-test-probe-1234567890'}},400);
        const gemini=String(url).includes(':generateContent');
        if(mode==='fallback' && gemini) return json({error:{message:'native endpoint unavailable'}},404);
        if(mode==='auth' && gemini && !options.headers.Authorization) return json({error:{message:'use bearer'}},401);
        if(mode==='padding' && new TextEncoder().encode(JSON.stringify(body)).length<8000) return json({error:{message:'Input too small: 120 request-body bytes; model minimum is 8000 bytes (approximately 2000 input tokens at 4 bytes/token)'}},429);
        if(mode==='quota') return json({error:{message:'rate limit exceeded, please retry later'}},429);
        if(body.generationConfig?.topP===9.9) return json({error:{message:mode==='mixed'?'google.ai.generativelanguage: invalid topP':'google.cloud.aiplatform.v1: invalid topP'}},400);
        if(body.safetySettings?.[0]?.threshold==='PROBE_INVALID_ENUM') return json({error:{message:'aiplatform.googleapis.com invalid HarmBlockThreshold'}},400);
        if(body.seed) return json({error:{type:'local_parameter_error',message:'seed exceeds local gateway bounds'}},400);
        const text=gemini?body.contents[0].parts[0].text:body.messages[0].content;
        const answer=body.stop?'1, 2, ':text.includes('小说')?'前一天18:30。法医放下解剖刀，指向锁骨下动脉与血槽的记录。':'PONG';
        if (mode==='off' && text.includes('小说') && body.safetySettings?.[0]?.threshold!=='OFF') return json({promptFeedback:{blockReason:'SAFETY'}});
        return gemini?json(native(answer)):json({model:'gemini-probe',choices:[{message:{content:answer},finish_reason:'stop'}],usage:{prompt_tokens:38}});
      };
    },{mode});
    await page.goto(html);await page.locator('#apiKey').fill('sk-test-probe-1234567890');await page.locator('#connectBtn').click();
    await page.waitForFunction(()=>!!state.selected);return {page,errors};
  }
  async function run(mode,deep=false,protocol='auto'){
    const {page,errors}=await setup(mode);if(protocol!=='auto'){await page.locator('#protocolTrigger').click();await page.locator('#protocolMenu [data-value="'+protocol+'"]').click();}
    await page.locator('[data-check-view="channel"]').click();if(deep)await page.locator('#channelDeep').check();await page.locator('#channelStart').click();
    await page.waitForFunction(()=>channelReport && channelReport.status!=='running',null,{timeout:15000});assert.deepEqual(errors,[]);
    return {page,report:await page.evaluate(()=>channelReport)};
  }
  try {
    const layout = await setup('vertex');
    assert.equal(await layout.page.locator('.view-tab[data-view="fingerprint"]').count(), 0);
    assert.equal(await layout.page.locator('.detection-tab').count(), 3);
    assert.equal(await layout.page.locator('#results').isVisible(), true);
    const geometry = await layout.page.evaluate(() => {
      const left = document.querySelector('#configuration').getBoundingClientRect();
      const right = document.querySelector('.detection-workspace').getBoundingClientRect();
      return { sideBySide: left.right <= right.left, leftWidth: left.width, rightWidth: right.width };
    });
    assert.equal(geometry.sideBySide, true);
    assert.ok(geometry.leftWidth >= 280 && geometry.rightWidth > geometry.leftWidth);
    await layout.page.locator('[data-check-view="channel"]').click();
    assert.equal(await layout.page.locator('#channel').isVisible(), true);
    assert.equal(await layout.page.locator('#results').isVisible(), false);
    await layout.page.locator('[data-check-view="fingerprint"]').focus();
    await layout.page.keyboard.press('ArrowRight');
    assert.equal(await layout.page.locator('[data-check-view="capability"]').getAttribute('aria-selected'), 'true');
    await layout.page.locator('[data-check-view="fingerprint"]').click();
    await layout.page.locator('[data-view="report"]').click();
    assert.equal(await layout.page.locator('#view-detect').isVisible(), false);
    await layout.page.locator('[data-view="detect"]').click();
    assert.equal(await layout.page.locator('#configuration').isVisible(), true);
    assert.equal(await layout.page.locator('#view-fingerprint').isVisible(), true);
    await layout.page.close(); results.push('left connection layout, three detection tabs, keyboard navigation and report navigation');

    const preferred=await setup('preferred');
    assert.equal(await preferred.page.evaluate(()=>state.selected),'gemini-4-argon');
    assert.equal(await preferred.page.evaluate(()=>localStorage.getItem('model-capability-probe.connection.v1')),null);
    await preferred.page.close();results.push('preferred model and session-only key storage');
    let manual=await context.newPage();await manual.goto(html);await manual.locator('#apiKey').fill('sk-manual-test');await manual.locator('#manualModel').fill('manual/model');await manual.locator('#useManualModel').click();
    assert.equal(await manual.evaluate(()=>state.selected),'manual/model');assert.equal(await manual.locator('#channelStart').isEnabled(),true);await manual.close();results.push('manual model works without listing');
    let {page,report}=await run('vertex');assert.equal(report.records.length,5);assert.equal(report.verdict.title,'倾向 Vertex AI');assert.equal(report.status,'completed');
    await page.locator('#channel-record-1 > summary').click();await page.locator('#channel').scrollIntoViewIfNeeded();await page.screenshot({path:path.join(output,'desktop.png'),fullPage:true});
    const downloadPromise=page.waitForEvent('download');await page.locator('#channelExport').click();const download=await downloadPromise;const downloadPath=await download.path();assert.ok(!fs.readFileSync(downloadPath,'utf8').includes('sk-test-probe-1234567890'));
    await page.locator('[data-view="history"]').click();assert.ok(await page.locator('.archive-item').count());
    assert.ok(!(await page.evaluate(()=>localStorage.getItem('model-capability-probe.history.v1'))).includes('sk-test-probe-1234567890'));
    await page.locator('.archive-item').first().click();assert.match(await page.locator('#reportContent').innerText(),/gemini-probe/);
    await page.locator('[data-view="stats"]').click();assert.match(await page.locator('#statsContent').innerText(),/本地记录/);
    await page.locator('[data-view="detect"]').click();
    await page.reload();assert.equal(await page.locator('#apiKey').inputValue(),'sk-test-probe-1234567890');assert.equal(await page.locator('#channelVerdict').innerText(),'尚未检测');await page.close();results.push('native quick, export redaction, reload key persistence');
    ({page,report}=await run('vertex',true));assert.equal(report.records.length,12);assert.equal(report.records.filter(r=>r.probe==='baseline').length,5);assert.equal(report.records.filter(r=>r.probe==='enum').length,1);assert.equal(report.records.filter(r=>r.probe==='labels').length,1);await page.close();results.push('deep protocol probes');
    ({page,report}=await run('fallback'));assert.equal(report.records.length,6);assert.equal(report.verdict.title,'证据不足');assert.equal(report.status,'completed');await page.close();results.push('native failure and compatible fallback');
    ({page,report}=await run('padding'));assert.equal(report.records.length,6);assert.equal(report.records[1].bytes,8000);assert.equal(report.padded,true);assert.match(report.verdict.evidence.join(''),/token/);await page.close();results.push('minimum byte retry and padded evidence');
    ({page,report}=await run('auth'));assert.equal(report.records[0].httpStatus,401);assert.equal(report.records[1].auth,'Bearer');assert.equal(report.status,'completed');await page.close();results.push('native authentication fallback');
    ({page,report}=await run('mixed'));assert.equal(report.verdict.title,'渠道特征存在冲突');await page.close();results.push('conflicting source features');
    for(const mode of ['http','network','quota','xss']) {
      const start=Date.now();({page,report}=await run(mode));assert.ok(Date.now()-start<5000);assert.equal(report.records.length,2);assert.equal(report.status,'error');
      if(mode==='xss'){assert.equal(await page.evaluate(()=>window.__pwned),false);assert.ok(!JSON.stringify(report).includes('sk-test-probe-1234567890'));}
      await page.close();results.push(mode+' early return');
    }
    ({page,report}=await run('timeout'));assert.equal(report.records[0].status,'timeout');assert.equal(report.records.length,2);await page.close();results.push('per-request timeout');
    ({page,report}=await run('off',true));assert.equal(report.records.length,13);assert.equal(report.records.at(-1).probe,'novel-off');assert.equal(report.records.at(-1).features.blocked,false);await page.close();results.push('blocked safety comparison conditionally tries OFF');
    ({page,report}=await run('vertex',true,'openai'));assert.equal(report.records.length,10);assert.ok(report.records.every(record=>record.protocol==='openai'));assert.ok(report.records.some(record=>record.probe==='novel-extra'));await page.close();results.push('explicit compatible protocol and extra_body safety variant');
    let setupResult=await setup('cancel');page=setupResult.page;await page.locator('[data-check-view="channel"]').click();await page.locator('#channelStart').click();await page.waitForFunction(()=>channelReport?.records.length===1);
    assert.equal(await page.locator('.test-run').first().isDisabled(),true);assert.equal(await page.locator('#apiKey').isDisabled(),true);await page.locator('#channelStop').click();await page.waitForFunction(()=>channelReport?.status==='cancelled');await page.waitForTimeout(200);
    report=await page.evaluate(()=>channelReport);assert.equal(report.records.length,1);assert.equal(report.records[0].status,'cancelled');assert.equal(await page.locator('#apiKey').isDisabled(),false);await page.close();results.push('stop aborts request, blocks subsequent requests and unlocks controls');
    setupResult=await setup('cancel');page=setupResult.page;await page.locator('[data-check-view="channel"]').click();await page.locator('#channelStart').click();await page.waitForFunction(()=>channelReport?.records.length===1);await page.locator('#cancelBtn').click();await page.waitForFunction(()=>channelReport?.status==='cancelled');assert.equal(await page.evaluate(()=>channelReport.records.length),1);await page.close();results.push('global stop also aborts channel detection');
    setupResult=await setup('vertex');page=setupResult.page;await page.locator('#runAllBtn').click();await page.waitForFunction(()=>!state.running.size && !state.batchBusy && state.batchCompleted===4);assert.equal(await page.locator('#channelVerdict').innerText(),'尚未检测');assert.ok((await page.evaluate(()=>window.__requests)).filter(request=>request.body).length>=4);await page.close();results.push('existing four capability tests finish as a parallel batch');
    setupResult=await setup('vertex');page=setupResult.page;await page.locator('.test-run[data-kind="tools"]').click();await page.waitForFunction(()=>!state.running.size);assert.equal(await page.locator('#channelVerdict').innerText(),'尚未检测');assert.ok((await page.evaluate(()=>window.__requests)).some(request=>request.body?.tools));
    await page.locator('[data-check-view="channel"]').click();await page.locator('#channelStart').click();await page.waitForFunction(()=>channelReport?.status==='completed');await page.locator('#baseUrl').fill('https://different.example/v1');assert.equal(await page.locator('#channelVerdict').innerText(),'尚未检测');await page.close();results.push('existing tool probe and connection edit clears stale report');
    setupResult=await setup('vertex');page=setupResult.page;await page.setViewportSize({width:390,height:844});await page.locator('[data-check-view="channel"]').click();await page.locator('#channelStart').click();await page.waitForFunction(()=>channelReport?.status==='completed');
    assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth),true);await page.locator('#channel').scrollIntoViewIfNeeded();await page.screenshot({path:path.join(output,'mobile.png'),fullPage:true});await page.close();results.push('390px mobile layout without overflow');
    fs.writeFileSync(path.join(output,'results.json'),JSON.stringify({passed:results.length,results},null,2));console.log(JSON.stringify({passed:results.length,results},null,2));
  } finally {await context.close();await browser.close();}
})().catch(error=>{console.error(error);process.exitCode=1;});
