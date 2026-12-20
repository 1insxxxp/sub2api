const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { chromium } = require(process.env.PROBE_PLAYWRIGHT_MODULE || 'playwright-core');
(async () => {
  const browser = await chromium.launch({ executablePath: process.env.PROBE_CHROME || '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome', headless: true });
  const results = [], base = process.env.PROBE_TEST_URL || 'http://127.0.0.1:4189/';
  async function setup(mode = 'success', mobile = false) {
    const page = await browser.newPage({ viewport: mobile ? { width: 390, height: 844 } : { width: 1280, height: 1000 }, acceptDownloads: true });
    const errors = []; page.on('pageerror', error => errors.push(error.message));
    await page.addInitScript(({ mode }) => {
      const original = window.fetch; window.__fingerprintRequests = [];
      window.fetch = async (url, options = {}) => {
        if (url !== '/api/fingerprint') return original(url, options);
        const body = JSON.parse(options.body); window.__fingerprintRequests.push(body);
        if (mode === 'network') throw new TypeError('Failed to fetch');
        if (mode === 'http') return new Response(JSON.stringify({ error: 'upstream rejected ' + body.key }), { status: 522 });
        if (mode === 'cancel') return new Promise((_, reject) => options.signal.addEventListener('abort', () => reject(new DOMException('Aborted', 'AbortError')), { once: true }));
        const events = [{ type: 'loading', message: 'loading reference' }, { type: 'ready', referenceBuiltAt: 'test-reference' }];
        for (let i = 0; i < 3; i++) events.push({ type: 'sample', index: i, state: 'waiting', expected_count: 300, count: 0 });
        if (mode !== 'failed') {
          events.push({ type: 'sample', index: 0, state: 'waiting', expected_count: 300, count: 0, milliseconds: 1500 });
          for (let i = 0; i < 3; i++) events.push({ type: 'sample', index: i, state: 'receiving', expected_count: 300, count: 17, milliseconds: 1800 });
        }
        for (let i = 0; i < 3; i++) events.push({ type: 'sample', index: i, state: mode === 'failed' ? 'failed' : 'complete', expected_count: 300, count: mode === 'failed' ? 0 : 300, status: mode === 'failed' ? 429 : 200, text: mode === 'failed' ? '' : '17, 200', error: mode === 'failed' ? 'rate limited' : null });
        events.push({ type: 'result', result: { model: body.model, protocol: body.protocol, referenceBuiltAt: 'test-reference', samples: [], error: mode === 'failed' ? '没有完整样本' : null,
          analysis: mode === 'failed' ? null : { ...(mode === 'partial' ? {decision:'partial'} : {}), evidence:{insufficient:true}, used_outputs: mode === 'partial' ? 1 : 3, probability_status: 'reference_calibrated', prediction_name: 'Test reference', results: [{ display_name: 'Test reference', probability: .8, score: 1.23 }, { display_name: '<img src=x onerror=window.__pwned=true>', probability: .2, score: .8 }] } } });
        if (mode === 'tokenizer') {
          const result = events.pop();
          events.push({ type: 'ranking', result: result.result });
          return new Response(new ReadableStream({ start(controller) {
            controller.enqueue(new TextEncoder().encode(events.map(event => JSON.stringify(event) + '\n').join('')));
            setTimeout(() => {
              controller.enqueue(new TextEncoder().encode(JSON.stringify({ type: 'tokenizer', run: { status: 'complete' } }) + '\n' + JSON.stringify(result) + '\n'));
              controller.close();
            }, 1500);
          } }), { headers: { 'content-type': 'application/x-ndjson' } });
        }
        return new Response(new ReadableStream({ start(controller) {
          const first = events.slice(0, 5).map(e => JSON.stringify(e) + '\n').join(''); controller.enqueue(new TextEncoder().encode(first));
          setTimeout(() => {
            if (mode === 'failed') {
              controller.enqueue(new TextEncoder().encode(events.slice(5).map(e => JSON.stringify(e) + '\n').join('')));
              controller.close(); return;
            }
            controller.enqueue(new TextEncoder().encode(JSON.stringify(events[5]) + '\n'));
            setTimeout(() => {
              controller.enqueue(new TextEncoder().encode(events.slice(6, 9).map(e => JSON.stringify(e) + '\n').join('')));
              setTimeout(() => { const bytes = new TextEncoder().encode(events.slice(9).map(e => JSON.stringify(e) + '\n').join(''));
                controller.enqueue(bytes.slice(0, 33)); controller.enqueue(bytes.slice(33)); controller.close(); }, 140);
            }, 120);
          }, 120);
        } }), { headers: { 'content-type': 'application/x-ndjson' } });
      };
    }, { mode });
    await page.goto(base);
    await page.locator('#baseUrl').fill('https://api.example.com/v1');
    await page.locator('#apiKey').fill('test-fingerprint-browser-secret');
    await page.locator('#manualModel').fill('vet/gemini-probe');
    await page.locator('#useManualModel').click();
    await page.locator('[data-check-view="fingerprint"]').click();
    return { page, errors };
  }
  try {
    let { page, errors } = await setup();
    await page.locator('#fingerprintStart').click();
    await page.waitForFunction(() => state.running.has('fingerprint'));
    assert.equal(await page.locator('#baseUrl').isDisabled(), true);
    assert.equal(await page.locator('#imageBtn').isDisabled(), true);
    await page.waitForFunction(() => document.querySelector('.fingerprint-sample-state')?.innerText.includes('等待首字节 1.5s'));
    assert.match(await page.locator('.fingerprint-sample-state').first().innerText(), /等待首字节 1.5s/);
    await page.waitForFunction(() => document.querySelector('.fingerprint-sample-state')?.innerText.includes('已解析 17 / 300'));
    assert.match(await page.locator('.fingerprint-sample-state').first().innerText(), /正在接收，已解析 17 \/ 300/);
    assert.match(await page.locator('.fingerprint-sample-meta').first().innerText(), /1.8s/);
    await page.waitForFunction(() => !state.running.size);
    assert.match(await page.locator('#fingerprintVerdict').innerText(), /已生成模型指纹排名/);
    assert.equal(await page.locator('.fingerprint-candidate').count(), 2);
    assert.match(await page.locator('.fingerprint-score').first().innerText(), /80.0%/);
    assert.equal(await page.evaluate(() => !!window.__pwned), false);
    assert.equal(await page.locator('#baseUrl').isDisabled(), false);
    const downloadPromise = page.waitForEvent('download'); await page.locator('#fingerprintExport').click();
    const download = await downloadPromise, report = JSON.parse(fs.readFileSync(await download.path(), 'utf8'));
    assert.equal(report.model, 'vet/gemini-probe'); assert.ok(!JSON.stringify(report).includes('test-fingerprint-browser-secret'));
    assert.deepEqual(errors, []);
    await page.locator('#baseUrl').fill('https://another.example/v1');
    assert.match(await page.locator('#fingerprintVerdict').innerText(), /尚未检测/);
    assert.equal(await page.locator('#fingerprintExport').isDisabled(), true);
    await page.close(); results.push('stream progress, input locking, candidates, safe rendering, export and stale result reset');

    ({ page } = await setup());
    await page.locator('#fingerprintProtocol').selectOption('responses');
    await page.locator('#fingerprintEffort').fill('high');
    await page.locator('#fingerprintTier').selectOption('fast');
    await page.locator('#fingerprintStream').uncheck(); await page.locator('#fingerprintParallel').uncheck();
    await page.locator('#fingerprintRelaxed').uncheck(); await page.locator('#fingerprintTokenizer').check(); await page.locator('#fingerprintImage').check();
    await page.locator('#fingerprintStart').click(); await page.waitForFunction(() => !state.running.size);
    const options = await page.evaluate(() => window.__fingerprintRequests[0]);
    assert.equal(options.protocol,'responses'); assert.equal(options.effort,'high'); assert.equal(options.serviceTier,'fast');
    for (const key of ['stream','parallel','relaxed']) assert.equal(options[key],false);
    for (const key of ['tokenizerProbe','image']) assert.equal(options[key],true);
    await page.close(); results.push('protocol, effort, tier and collection options are forwarded');

    ({ page } = await setup('tokenizer'));
    await page.locator('#fingerprintTokenizer').check();
    await page.locator('#fingerprintStart').click();
    await page.waitForFunction(() => document.querySelectorAll('.fingerprint-candidate').length === 2);
    assert.equal(await page.evaluate(() => state.running.has('fingerprint')), true);
    await page.waitForFunction(() => document.querySelector('#fingerprintActivity').textContent.includes('分词探测'));
    assert.match(await page.locator('#fingerprintActivity').innerText(), /分词探测/);
    assert.match(await page.locator('#fingerprintVerdict').innerText(), /已生成模型指纹排名/);
    await page.waitForFunction(() => !state.running.size);
    assert.equal(await page.locator('.fingerprint-candidate').count(), 2);
    assert.equal(await page.locator('#fingerprintTokenizerResult').isVisible(), true);
    await page.close(); results.push('rankings appear before optional tokenizer completion without duplicate candidates');

    ({ page } = await setup('partial'));
    await page.locator('#fingerprintStart').click(); await page.waitForFunction(() => !state.running.size);
    assert.match(await page.locator('#fingerprintVerdict').innerText(), /证据有限/);
    assert.doesNotMatch(await page.locator('#fingerprintCandidates').innerText(), /80.0%/);
    await page.close(); results.push('partial samples never display calibrated probability');

    ({ page } = await setup('failed'));
    await page.locator('#fingerprintStart').click(); await page.waitForFunction(() => !state.running.size);
    assert.match(await page.locator('#fingerprintVerdict').innerText(), /无法/);
    assert.equal(await page.locator('.fingerprint-candidate').count(), 0);
    assert.equal(await page.locator('[data-state="failed"].fingerprint-sample').count(), 3);
    await page.close(); results.push('failed samples show errors without model ranking');

    ({ page } = await setup('http'));
    const start = Date.now(); await page.locator('#fingerprintStart').click(); await page.waitForFunction(() => !state.running.size);
    assert.ok(Date.now() - start < 5000); assert.match(await page.locator('#fingerprintConclusion').innerText(), /522/);
    assert.ok(!(await page.locator('#view-fingerprint').innerText()).includes('test-fingerprint-browser-secret'));
    await page.close(); results.push('HTTP errors return immediately and redact credentials');

    ({ page } = await setup('cancel'));
    await page.locator('#fingerprintStart').click(); await page.locator('#fingerprintStop').click();
    await page.waitForFunction(() => !state.running.size);
    assert.match(await page.locator('#fingerprintVerdict').innerText(), /已停止/);
    assert.equal(await page.locator('#fingerprintStart').isDisabled(), false);
    await page.close(); results.push('cancellation unlocks inputs and supports retry');

    ({ page, errors } = await setup('success', true));
    await page.locator('#fingerprintStart').click(); await page.waitForFunction(() => !state.running.size);
    assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth), true);
    assert.deepEqual(errors, []);
    const output = process.env.PROBE_TEST_OUTPUT || '/tmp/model-fingerprint-browser'; fs.mkdirSync(output, { recursive: true });
    await page.screenshot({ path: path.join(output, 'fingerprint-mobile.png'), fullPage: true });
    await page.close(); results.push('390px mobile layout fits viewport');
    ({ page } = await setup('network'));
    await page.locator('#fingerprintStart').click(); await page.waitForFunction(() => !state.running.size);
    assert.match(await page.locator('#fingerprintConclusion').innerText(), /本地服务/);
    assert.equal(await page.locator('#fingerprintStart').isDisabled(), false);
    await page.close(); results.push('backend disconnect explains recovery and unlocks retry');

    ({ page } = await setup());
    await page.locator('#protocolTrigger').click(); await page.locator('.protocol-option[data-value="gemini"]').click();
    await page.locator('#fingerprintStart').click(); await page.waitForFunction(() => !state.running.size);
    assert.equal(await page.evaluate(() => window.__fingerprintRequests[0].protocol), 'gemini');
    await page.locator('#protocolTrigger').click(); await page.locator('.protocol-option[data-value="openai"]').click();
    assert.match(await page.locator('#fingerprintVerdict').innerText(), /尚未检测/);
    await page.close(); results.push('explicit native protocol is used and changing protocol clears prior results');
    console.log(JSON.stringify({ passed: results.length, results }, null, 2));
  } finally { await browser.close(); }
})().catch(error => { console.error(error); process.exitCode = 1; });
