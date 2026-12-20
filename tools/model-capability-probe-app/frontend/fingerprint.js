'use strict';
(() => {
  let report = null, connection = '';
  const labels = { queued: '排队中', waiting: '已提交，等待首字节', receiving: '正在接收上游内容', complete: '采样完成', incomplete: '数字数量不足', truncated: '有效样本（已截断）', failed: '请求失败', cancelled: '已停止' };
  const summary = (title, message, tone = 'idle') => {
    el('fingerprintVerdict').textContent = title;
    el('fingerprintConclusion').textContent = message;
    el('fingerprintSummary').dataset.tone = tone;
  };
  function sync() {
    const running = state.running.has('fingerprint');
    const current = JSON.stringify([state.root, state.key, state.selected, state.protocolMode]);
    if (!running && current !== connection) {
      connection = current; report = null; resetSamples();
      summary('尚未检测', '检测比较数字分布与参考模型，提供相近候选排名。');
      el('fingerprintActivity').textContent = '等待开始';
      el('fingerprintReference').textContent = 'Dubias 检测引擎与参考库随项目固定，本地评分。';
    }
    el('fingerprintStart').disabled = busy() || !state.selected;
    el('fingerprintStop').disabled = !running;
    el('fingerprintOptions').disabled = busy();
    el('fingerprintExport').disabled = running || !report;
    el('fingerprintModel').textContent = state.selected || '请先在上方选择模型';
  }
  function resetSamples() {
    el('fingerprintCandidates').replaceChildren();
    el('fingerprintTokenizerResult').hidden = true; el('fingerprintTokenizerText').textContent = '';
    el('fingerprintSamples').replaceChildren();
    for (let index = 0; index < 3; index++) {
      const card = document.createElement('article'); card.className = 'fingerprint-sample'; card.dataset.state = 'queued';
      const title = document.createElement('h3'); title.textContent = `采样 ${index + 1}`;
      const status = document.createElement('p'); status.className = 'fingerprint-sample-state'; status.textContent = '等待开始';
      const meta = document.createElement('p'); meta.className = 'fingerprint-sample-meta';
      const details = document.createElement('details'), caption = document.createElement('summary'), output = document.createElement('pre');
      caption.textContent = '查看响应与用量'; details.append(caption, output); details.hidden = true;
      card.append(title, status, meta, details); el('fingerprintSamples').append(card);
    }
  }
  function sampleEvent(event) {
    if (!Number.isInteger(event.index) || event.index < 0 || event.index > 2) return;
    const card = el('fingerprintSamples').children[event.index];
    card.dataset.state = event.state;
    const elapsed = Number.isFinite(event.milliseconds) ? (event.milliseconds / 1000).toFixed(1) + 's' : '';
    const stateLabel = labels[event.state] || '处理中';
    card.querySelector('.fingerprint-sample-state').textContent = event.state === 'waiting' && elapsed
      ? `已提交，等待首字节 ${elapsed}`
      : event.state === 'receiving' && event.count > 0
        ? `正在接收，已解析 ${event.count} / ${event.expected_count} 个数字` : stateLabel;
    const pieces = [`${event.count || 0} / ${event.expected_count || '—'} 个数字`];
    if (event.status) pieces.push(`HTTP ${event.status}`);
    if (elapsed) pieces.push(elapsed);
    card.querySelector('.fingerprint-sample-meta').textContent = pieces.join(' · ');
    if (event.text || event.error || event.usage) {
      card.querySelector('details').hidden = false;
      card.querySelector('pre').textContent = safeMessage(event.error || event.text || '') + (event.usage ? '\n\n用量\n' + safeMessage(JSON.stringify(event.usage, null, 2)) : '');
    }
  }
  function showResult(result) {
    report = result;
    if (result.tokenizer) { el('fingerprintTokenizerResult').hidden = false; el('fingerprintTokenizerText').textContent = safeMessage(JSON.stringify(result.tokenizer, null, 2)); }
    el('fingerprintCandidates').replaceChildren();
    const analysis = result.analysis;
    if (!analysis || ['not_model', 'unscorable'].includes(analysis.decision) || !analysis.results?.length) {
      summary('本次无法给出可靠排名', result.error || analysis?.evidence?.reason || '返回内容未满足评分要求，请查看采样响应。', 'review');
      return;
    }
    const partial = analysis.decision === 'partial' || analysis.used_outputs !== 3;
    summary(partial ? '已生成参考排名 · 证据有限' : '已生成模型指纹排名',
      `${analysis.prediction_name || analysis.prediction} 与本次数字样本最相近。${partial ? '有效样本不足或区分度有限，请谨慎解读。' : ''}排名无法确认模型身份。`, partial ? 'review' : 'success');
    const calibrated = analysis.probability_status === 'reference_calibrated' && analysis.used_outputs === 3;
    for (const [index, candidate] of analysis.results.slice(0, 5).entries()) {
      const row = document.createElement('div'); row.className = 'fingerprint-candidate';
      const rank = document.createElement('span'); rank.className = 'fingerprint-rank'; rank.textContent = String(index + 1).padStart(2, '0');
      const name = document.createElement('span'); name.textContent = candidate.display_name || candidate.model;
      const value = document.createElement('span'); value.className = 'fingerprint-score';
      value.textContent = calibrated && Number.isFinite(candidate.probability)
        ? `参考库内概率 ${(candidate.probability * 100).toFixed(1)}%`
        : `排名分数 ${Number.isFinite(candidate.score) ? candidate.score.toFixed(4) : '—'}`;
      row.append(rank, name, value); el('fingerprintCandidates').append(row);
    }
  }
  async function start() {
    if (busy() || !state.selected) return;
    const model = state.models.find(item => item.id === state.selected); if (!model) return;
    const context = contextSnapshot(model), protocol = el('fingerprintProtocol').value === 'auto' ? protocolCandidates(context)[0] : el('fingerprintProtocol').value;
    const options = { stream: el('fingerprintStream').checked, parallel: el('fingerprintParallel').checked, relaxed: el('fingerprintRelaxed').checked,
      effort: el('fingerprintEffort').value.trim(), serviceTier: el('fingerprintTier').value, tokenizerProbe: el('fingerprintTokenizer').checked, image: el('fingerprintImage').checked };
    const run = newRun(context, 900000), controller = new AbortController();
    run.controllers.add(controller); state.running.set('fingerprint', run); report = null;
    resetSamples(); renderSelected();
    summary('正在开始检测', '正在连接本地后端。按所选设置发送三组挑战，单组最长 250 秒。', 'running');
    el('fingerprintReference').textContent = '参考库等待加载';
    const started = performance.now(); let phase = '准备采样', received = false;
    const ticker = setInterval(() => { el('fingerprintActivity').textContent = phase + ' · ' + ((performance.now() - started) / 1000).toFixed(1) + 's'; }, 200);
    const timer = setTimeout(() => controller.abort(), 900000);
    const accept = event => {
      if (event.type === 'loading') { phase = '加载本地参考库'; summary('正在加载参考库', event.message, 'running'); }
      if (event.type === 'ready') {
        phase = options.parallel ? '并发采样中' : '依次采样中';
        el('fingerprintReference').textContent = `参考库构建时间 ${event.referenceBuiltAt || '未知'} · Dubias 9db0f21`;
        summary('三组挑战采样中', '完成后将与本地参考模型库比较。错误和截断会单独显示。', 'running');
      }
      if (event.type === 'sample') sampleEvent(event);
      if (event.type === 'tokenizer') { el('fingerprintTokenizerResult').hidden = false; el('fingerprintTokenizerText').textContent = safeMessage(JSON.stringify(event.run, null, 2)); }
      if (event.type === 'error') throw new Error(safeMessage(event.error));
      if (event.type === 'ranking') { showResult(event.result); phase = '指纹评分已完成，继续分词探测'; }
      if (event.type === 'result') { received = true; showResult(event.result); phase = '检测结束'; }
    };
    try {
      await loadProxyConfiguration();
      controller.signal.throwIfAborted();
      const response = await fetch('/api/fingerprint', { method: 'POST', headers: { 'content-type': 'application/json' }, signal: controller.signal,
        body: JSON.stringify({ root: context.root, key: context.key, model: protocol === 'gemini' ? context.nativeId : context.openaiId, protocol, ...options }) });
      if (!response.ok) {
        const text = await readResponseText(response, controller); let detail;
        try { detail = JSON.parse(text).error; } catch (_) {}
        throw new Error(`HTTP ${response.status} · ${safeMessage(detail || '指纹检测请求失败')}`);
      }
      if (!response.body) throw new Error('浏览器未提供可读取的响应流');
      const reader = response.body.getReader(), decoder = new TextDecoder(); let buffer = '', bytes = 0;
      try {
        while (true) {
          const { done, value } = await reader.read();
          if (done) { buffer += decoder.decode(); break; }
          bytes += value.byteLength; if (bytes > 2 * 1024 * 1024) throw new Error('指纹检测响应超过大小限制');
          buffer += decoder.decode(value, { stream: true });
          let split;
          while ((split = buffer.indexOf('\n')) >= 0) {
            const line = buffer.slice(0, split); buffer = buffer.slice(split + 1);
            if (line.trim()) accept(JSON.parse(line));
          }
        }
        if (buffer.trim()) accept(JSON.parse(buffer));
      } finally { await reader.cancel().catch(() => {}); reader.releaseLock(); }
      if (!received) throw new Error('检测连接提前断开，未收到评分结果，请确认本地后端仍在运行。');
    } catch (error) {
      const stopped = run.cancelled;
      summary(stopped ? '检测已停止' : '本次检测未完成', stopped ? '已取消本地请求。已发送的请求可能仍由上游计费。' : controller.signal.aborted ? '检测已超过 15 分钟总时限。已发送的请求可能仍由上游计费。' : error instanceof TypeError ? '连接指纹检测后端失败，请确认本地服务仍在运行后重试。' : safeMessage(error.message || error), 'error');
      phase = stopped ? '已停止' : '检测未完成';
      for (const card of el('fingerprintSamples').children) if (['queued', 'waiting', 'receiving'].includes(card.dataset.state)) {
        card.dataset.state = 'cancelled'; card.querySelector('.fingerprint-sample-state').textContent = stopped ? '已停止' : '未完成';
      }
    } finally {
      clearTimeout(timer); clearInterval(ticker); state.running.delete('fingerprint');
      el('fingerprintActivity').textContent = phase + ' · ' + ((performance.now() - started) / 1000).toFixed(1) + 's'; renderSelected();
    }
  }
  el('fingerprintStart').addEventListener('click', start);
  el('fingerprintStop').addEventListener('click', () => { const run = state.running.get('fingerprint'); if (run) cancelRun(run); });
  el('fingerprintExport').addEventListener('click', () => {
    if (!report) return;
    const blob = new Blob([JSON.stringify(channelRedact(report, state.key), null, 2)], { type: 'application/json' });
    const url = URL.createObjectURL(blob), anchor = document.createElement('a'); anchor.href = url; anchor.download = 'model-fingerprint-' + Date.now() + '.json';
    anchor.click(); setTimeout(() => URL.revokeObjectURL(url), 1000);
  });
  window.probeFingerprint = { sync };
  resetSamples(); sync();
})();
