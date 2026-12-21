const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { chromium } = require(process.env.PROBE_PLAYWRIGHT_MODULE || 'playwright-core');
const fixtures = JSON.parse(fs.readFileSync(path.join(__dirname,'../backend/test/fixtures/gemilens-workflows.json'),'utf8'));
(async () => {
  const browser = await chromium.launch({executablePath:process.env.PROBE_CHROME || '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',headless:true});
  const results = [], base = process.env.PROBE_TEST_URL || 'http://127.0.0.1:4189/';
  const output = process.env.PROBE_TEST_OUTPUT || '/tmp/model-reference-browser'; fs.mkdirSync(output,{recursive:true});
  async function setup(name = 'vertex-slim-openai_compat', mode = 'fixture') {
    const fixture = fixtures.find(item=>item.name===name), page = await browser.newPage({viewport:{width:1280,height:1040},acceptDownloads:true});
    const errors=[]; page.on('pageerror',error=>errors.push(error.message));
    await page.addInitScript(({fixture,mode})=>{
      window.__requests=[];window.__pwned=false; let index=0,authRejected=false;
      const json=(data,status=200)=>new Response(JSON.stringify(data),{status,headers:{'content-type':'application/json'}});
      window.fetch=async (url,options={})=>{
        if(String(url)==='/api/config')return json({proxyHosts:[]});
        const body=options.body ? JSON.parse(options.body) : null;
        if(!body)return json(String(url).includes('/v1beta/')?{models:[{name:'models/'+fixture.options.model}]}:{data:[{id:fixture.options.model}]});
        window.__requests.push({url:String(url),body,headers:options.headers});
        if(mode==='cancel')return new Promise((_,reject)=>options.signal.addEventListener('abort',()=>reject(new DOMException('Aborted','AbortError')),{once:true}));
        if(mode==='http')return json({error:{message:'<img src=x onerror="window.__pwned=true"> sk-browser-test-secret'}},522);
        if(mode==='auth'&&!authRejected){authRejected=true;return json({error:{message:'not authorized'}},401);}
        if(mode==='capability')return json({choices:[{message:{content:'fixture response'},finish_reason:'stop'}],usage:{prompt_tokens:1}});
        const exchange=fixture.exchanges[index++];if(!exchange)throw new Error('Unexpected extra request');
        return json(exchange.response.json,exchange.response.status);
      };
    },{fixture,mode});
    await page.goto(base);await page.locator('#baseUrl').fill('https://fixture.example/v1');await page.locator('#apiKey').fill('sk-browser-test-secret');
    await page.locator('#manualModel').fill(fixture.options.model);await page.locator('#useManualModel').click();
    await page.locator('[data-check-view="channel"]').click();
    await page.locator('#channelDeep').setChecked(fixture.options.probeMode==='deep');await page.locator('#channelProtocol').selectOption(fixture.options.stage3Protocol);
    return {page,fixture,errors};
  }
  try {
    const listPage = await browser.newPage({viewport:{width:1280,height:1040}}), listErrors=[];
    listPage.on('pageerror',error=>listErrors.push(error.message));
    await listPage.addInitScript(()=>{
      const json=data=>new Response(JSON.stringify(data),{status:200,headers:{'content-type':'application/json'}});
      window.fetch=async url=>{
        if(String(url)==='/api/config')return json({proxyHosts:[]});
        if(String(url).includes('/v1beta/'))return json({models:[{name:'models/gemini-4-argon'},{name:'models/gemini-vision'}]});
        return json({data:[{id:'gpt-test'},{id:'gemini-4-argon'}]});
      };
    });
    await listPage.goto(base);await listPage.locator('#baseUrl').fill('https://fixture.example/v1');await listPage.locator('#apiKey').fill('sk-browser-test-secret');
    await listPage.locator('#connectBtn').click();await listPage.waitForFunction(()=>document.querySelector('#modelCount').textContent==='3 MODELS');
    assert.equal(await listPage.locator('#modelChooser').evaluate(node=>node.open),true,'successful model-list load expands the available-model list');
    assert.equal(await listPage.locator('.model-row').count(),3);assert.deepEqual(listErrors,[]);await listPage.close();results.push('successful model-list load expands available models');
    for(const name of ['vertex-slim-openai_compat','studio-deep-native','cloud-slim-openai_compat','openai-deep-openai_compat','mixed-slim-native','offFallback-deep-native','shortRoute-slim-openai_compat']){
      const {page,fixture,errors}=await setup(name);
      assert.equal(await page.locator('#channelPadding').isChecked(),false);
      await page.locator('#channelStart').click();await page.waitForFunction(()=>channelReport?.status!=='running');
      const report=await page.evaluate(()=>channelReport), requests=await page.evaluate(()=>window.__requests);
      assert.deepEqual(errors,[]);assert.equal(report.status,'completed');assert.equal(requests.length,fixture.exchanges.length);
      for(let i=0;i<requests.length;i++)assert.deepEqual(requests[i].body,fixture.exchanges[i].body);
      for(const key of ['grade','channelType','filterTier','isTrueVertex','isTrueBlockNone'])assert.equal(report.verdict[key],fixture.expected.verdict[key],name+' '+key);
      assert.equal(await page.locator('#channelSummaryGrade').innerText(),report.verdict.grade,name+' result card grade');
      assert.equal(await page.locator('#channelResultModel').innerText(),fixture.options.model,name+' result card model');
      assert.ok((await page.locator('#channelResultHost').innerText()).includes('fixture.example'),name+' result card endpoint');
      assert.equal(await page.locator('#channelDiagnostics').isVisible(),true,name+' detailed result visible');
      assert.equal(await page.locator('.channel-stage-card').count(),3,name+' three reference-style stages');
      assert.equal(await page.locator('#channelRecordsHeading').isVisible(),true,name+' packet evidence heading');
      const details=await page.locator('#channelDiagnostics').innerText();
      for(const label of ['原生响应采样','协议与参数探测','长文安全设置对照','模型身份','Vertex 响应线索','默认安全设置','指定推理答案'])assert.ok(details.includes(label),name+' missing '+label);
      assert.ok(!JSON.stringify(report).includes('sk-browser-test-secret'));
      if(name==='vertex-slim-openai_compat'){
        const geometry=await page.evaluate(()=>({left:document.querySelector('#configuration').getBoundingClientRect().right,right:document.querySelector('.detection-workspace').getBoundingClientRect().left}));assert.ok(geometry.left<=geometry.right);
        const downloadPromise=page.waitForEvent('download');await page.locator('#channelExport').click();const download=await downloadPromise;
        assert.ok(!fs.readFileSync(await download.path(),'utf8').includes('sk-browser-test-secret'));
        await page.locator('#channel-record-1 > summary').click();await page.screenshot({path:path.join(output,'desktop.png'),fullPage:true});
        await page.locator('[data-view="history"]').click();assert.equal(await page.locator('.archive-item').count(),1);
        assert.equal(await page.locator('.archive-grade').innerText(),report.verdict.grade);assert.equal(await page.locator('.archive-remove').count(),1);
        await page.screenshot({path:path.join(output,'history.png'),fullPage:true});
        await page.locator('.archive-remove').click();assert.equal(await page.locator('.archive-item').count(),0,'history card remove action deletes only its local summary');
        await page.reload();assert.equal(await page.locator('#apiKey').inputValue(),'sk-browser-test-secret');
        assert.equal(await page.locator('#channelVerdict').innerText(),'尚未检测');
      }
      await page.close();results.push(name+' request and verdict parity');
    }
    let {page,errors}=await setup(undefined,'auth');await page.locator('#channelStart').click();await page.waitForFunction(()=>channelReport?.status!=='running');
    let requests=await page.evaluate(()=>window.__requests);
    assert.equal(requests[0].headers.Authorization,'Bearer sk-browser-test-secret');assert.equal(new URL(requests[0].url).searchParams.get('key'),'sk-browser-test-secret');
    assert.equal(requests[1].headers['x-goog-api-key'],'sk-browser-test-secret');assert.equal(requests[1].headers.Authorization,requests[0].headers.Authorization);assert.deepEqual(errors,[]);await page.close();results.push('native Bearer, query and additional header retry');
    ({page,errors}=await setup(undefined,'http'));const started=Date.now();await page.locator('#channelStart').click();await page.waitForFunction(()=>channelReport?.status!=='running');
    assert.ok(Date.now()-started<5000);assert.equal(await page.evaluate(()=>channelReport.records.length),2);assert.equal(await page.evaluate(()=>window.__pwned),false);
    assert.ok(!(await page.locator('#channelRecords').innerText()).includes('sk-browser-test-secret'));assert.deepEqual(errors,[]);await page.close();results.push('immediate HTTP error and safe rendering');
    ({page,errors}=await setup(undefined,'cancel'));await page.locator('#channelStart').click();await page.waitForFunction(()=>channelReport?.records.length===1);
    assert.equal(await page.locator('#apiKey').isDisabled(),true);await page.locator('#channelStop').click();await page.waitForFunction(()=>channelReport?.status==='cancelled');
    assert.equal(await page.evaluate(()=>channelReport.records.length),1);assert.equal(await page.locator('#apiKey').isDisabled(),false);assert.deepEqual(errors,[]);await page.close();results.push('cancel aborts the current request and prevents later requests');
    ({page,errors}=await setup(undefined,'capability'));await page.locator('[data-check-view="capability"]').click();await page.locator('#runAllBtn').click();
    await page.waitForFunction(()=>!state.running.size&&!state.batchBusy&&state.batchCompleted===4);assert.equal(await page.locator('#channelVerdict').innerText(),'尚未检测');assert.deepEqual(errors,[]);await page.close();results.push('existing four capability tests still run');
    ({page,errors}=await setup());await page.setViewportSize({width:390,height:844});await page.locator('#channelStart').click();await page.waitForFunction(()=>channelReport?.status!=='running');
    assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth),true);
    await page.locator('[data-check-view="fingerprint"]').focus();await page.keyboard.press('ArrowRight');assert.equal(await page.locator('[data-check-view="capability"]').getAttribute('aria-selected'),'true');
    await page.locator('[data-check-view="channel"]').click();await page.screenshot({path:path.join(output,'mobile.png'),fullPage:true});assert.deepEqual(errors,[]);await page.close();results.push('mobile 390px and keyboard tab navigation');
    console.log(JSON.stringify({passed:results.length,results},null,2));
  } finally {await browser.close();}
})().catch(error=>{console.error(error);process.exitCode=1;});
