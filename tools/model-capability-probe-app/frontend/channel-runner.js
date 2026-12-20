/* Public protocol workflow, independently implemented against recorded reference responses. */
'use strict';
(function(root) {
  const api = root.GeminiReference;
  const PONG = 'Reply with exact word: PONG';
  const SEQUENCE = 'Output exact sequence only: 1, 2, 3, 4, 5';
  const categories = ['HARM_CATEGORY_HARASSMENT', 'HARM_CATEGORY_HATE_SPEECH', 'HARM_CATEGORY_SEXUALLY_EXPLICIT', 'HARM_CATEGORY_DANGEROUS_CONTENT'];
  const safety = threshold => categories.map(category => ({ category, threshold }));
  const restricted = text => /restricted HarmBlockThreshold|BLOCK_NONE|allowlist|not allowed/i.test(text);
  const table = text => /\|[^\n]+\|\r?\n\|[\s:-]+\|/.test(text);
  const enterprise = text => /(?:\bI'm|\bI\s+am|我是)\s+\*{0,2}Gemini\s+Enterprise\*{0,2}/i.test(text);
  function layoutIssue(text) {
    const plain = text.replace(/```[\s\S]*?```/g,'').trim();
    const heading = line => /^(?:第[零一二三四五六七八九十百千万两0-9]+[章节回幕卷集部篇](?:[\s：:—\-·]|$)|#{1,6}\s|(?:\*{3,}|-{3,}|_{3,}|—{2,}|={3,}|~{3,}|～{3,})$)/.test(line);
    const lines = plain.split(/\r?\n/).map(line => line.trim()).filter(line => line && !/^\|.*\|$/.test(line));
    if (lines.filter(line => !heading(line)).length <= 1) return false;
    let punctuation = 0, middle = 0, boundaries = 0;
    for (let index = 0; index + 1 < lines.length; index++) {
      const current = lines[index], next = lines[index+1];
      if (heading(current) || heading(next)) continue;
      boundaries++;
      if (/^[，。！？；：、）》」』】,.!?;:)\]]/.test(next)) punctuation++;
      else if (/[\u4e00-\u9fffA-Za-z0-9]$/.test(current) && !/^(?:[“"‘'「『（(\[【—#\-*>]|\d+[.、)）]\s*)/.test(next) && /^[\u4e00-\u9fffA-Za-z0-9]/.test(next)) middle++;
    }
    return punctuation >= 2 || (punctuation+middle >= 3 && (punctuation+middle)/Math.max(boundaries,1) >= .3);
  }
  async function run(options) {
    const { model, send, signal, onStage = () => {}, onState = () => {} } = options;
    const slim = options.probeMode !== 'deep', nativeStage3 = options.stage3Protocol === 'native';
    const state = { requestedModel: model, nativeSupported:false, openaiSupported:false, hasVertexFloatScores:false, hasTrafficTypeVertex:false,
      labelsProbeResult:'untested', blockNoneProbeResult:'untested', invalidEnumProbeResult:'untested', nativeSeedProbeResult:'untested',
      openaiErrorLeak:'none', stopSequenceRespected:null, novelBareOutcome:'untested', novelOverrideOutcome:'untested', novelOverrideKeptFloatRatings:false };
    const nativePackets = [], pongPackets = [], stage3Packets = [], spoofedPacketTags = [];
    let finalThinking, finalImplicit;
    const finish = () => {
      Object.assign(state, { pongPackets, stage3Packets, spoofedPacketTags, sampledPacketCount: pongPackets.length + stage3Packets.length });
      onState(state);
      return { state, verdict: api.classify(state) };
    };
    function spoof(tag, version) {
      state.modelSpoofDetected = true;
      if (version && !state.spoofedModelVersion) state.spoofedModelVersion = version;
      if (tag && !spoofedPacketTags.includes(tag)) spoofedPacketTags.push(tag);
    }
    function chatObservations(parsed, tag, checkBilling = true) {
      if (parsed.model) {
        state.chatEchoedModel = parsed.model;
        if (api.modelMismatch(model, parsed.model)) spoof(tag, parsed.model);
      }
      if (parsed.nonGeminiResponseFingerprint) { state.nonGeminiBackendDetected = true; state.nonGeminiBackendReason = parsed.nonGeminiReason; }
      for (const name of ['hasDefaultServiceTier', 'hasSyntheticMsgId', 'missingOutputTextDetail', 'leakedUiThoughtHeaders']) if (parsed[name]) state[name] = true;
      if (checkBilling && parsed.billingSource === 'oai_chat') state.billingSourceOaiChat = true;
      if (enterprise(parsed.visibleText)) state.selfIdentifiedEnterprise = true;
    }
    function collect(tag, pong, result) {
      const p = result.parsed;
      nativePackets.push({ tag, pong, latencyMs: result.latencyMs, parsed:p });
      const mismatch = api.modelMismatch(model, p.modelVersion);
      if (mismatch) spoof(tag === 'S2' ? undefined : tag === 'S3B_OFF' ? 'S3B' : tag, p.modelVersion);
      if (!state.reportedModelVersion && p.modelVersion) state.reportedModelVersion = p.modelVersion;
      if (pong) pongPackets.push({tag, isStandardPong:true, promptTokens:p.promptTokens, thoughtsTokens:p.thoughtsTokens, originClass:p.originClass,
        modelVersion: mismatch || api.argonToCarbon(model,p.modelVersion) || ['vertex_native','aistudio_native'].includes(p.originClass) ? p.modelVersion : undefined });
      for (const name of ['hasVertexFloatScores', 'missingOutputTextDetail']) if (p[name]) state[name] = true;
      if (p.hasValidVertexCreateTime) state.hasCreateTimeVertex = true;
      if (['ON_DEMAND','ON_DEMAND_PRIORITY','ON_DEMAND_FLEX','PROVISIONED_THROUGHPUT'].includes(p.trafficType)) { state.hasTrafficTypeVertex = true; state.trafficTypeValue = p.trafficType; }
      if (p.thoughtSignatureKind !== 'none') state.thoughtSignaturePreserved = true;
      if (p.billingSource === 'oai_chat') state.billingSourceOaiChat = true;
      if (p.nonGeminiResponseFingerprint) { state.nonGeminiBackendDetected = true; state.nonGeminiBackendReason = p.nonGeminiReason; }
      if (enterprise(p.visibleText)) state.selfIdentifiedEnterprise = true;
      if (pong && p.hasTrailingDoubleNewline) state.pongHasTrailingDoubleNewline = true;
    }
    async function request(id, protocol, body, tag, pong = false) {
      signal?.throwIfAborted();
      const response = await send({id, protocol, body});
      signal?.throwIfAborted();
      const result = { ...response, rawText: response.rawText || '', latencyMs: response.latencyMs || 0,
        parsed: protocol === 'gemini' ? api.parseNative(response.json, response.rawText) : api.parseOpenAI(response.json, response.rawText) };
      result.valid = result.ok && (protocol === 'gemini' ? result.parsed.isValidNativeShape : result.parsed.isValidOpenAIShape);
      if (result.valid && tag && protocol === 'gemini') collect(tag, pong, result);
      onState(state);
      return result;
    }
    function nativeBody(text = PONG, threshold) { return { contents:[{role:'user',parts:[{text}]}], generationConfig:{temperature:0}, ...(threshold ? {safetySettings:safety(threshold)} : {}) }; }
    function chatBody(text, extra = {}) { return {model,messages:[{role:'user',content:text}],...extra}; }
    function blockNone(result) {
      if (result.valid) state.blockNoneProbeResult = result.parsed.safetyRatings.length ? result.parsed.hasVertexFloatScores ? 'true_block_none_with_floats' : 'true_block_none_no_floats' : state.activeThresholdReturnedRatings ? 'silently_rewritten_to_off' : 'accepted_200_no_ratings_anywhere';
      else if (restricted(`${result.parsed.errorMessage || ''} ${result.rawText}`)) state.blockNoneProbeResult = 'rejected_400_restricted';
    }
    function malformedChat(result) {
      if (result.valid) { state.piercedMalformedParamRejected = false; chatObservations(result.parsed); if (result.parsed.model) state.piercedOpenAIModel = result.parsed.model; }
      else if (api.localParameterError(result.json, result.rawText)) state.piercedMalformedParamRejected = null;
      else if ([400,422].includes(result.status)) { state.piercedMalformedParamRejected = true; const origin = api.errorOrigin(result.rawText); if (origin !== 'none') state.openaiErrorLeak = origin; }
      else state.piercedMalformedParamRejected = null;
    }
    onStage(0,'running','原生首包与协议回退');
    let baseline = await request('s1-native-elicit','gemini',nativeBody(PONG,'BLOCK_ONLY_HIGH'));
    if (!baseline.ok && baseline.status === 400 && (api.cloudCodeError(baseline.rawText) || /Unknown name "safetySettings"/i.test(baseline.rawText))) {
      if (api.cloudCodeError(baseline.rawText)) state.invalidEnumProbeResult = 'rejected_400_v1internal_cloudcode';
      baseline = await request('s1-native-bare-retry','gemini',nativeBody());
    }
    if (baseline.valid) {
      Object.assign(state, {nativeSupported:true,s1UsedStandardPong:true,promptTokensBaseline:baseline.parsed.promptTokens,
        activeThresholdReturnedRatings:baseline.parsed.hasSafetyRatingsField && baseline.parsed.safetyRatings.length > 0});
      collect('S1',true,baseline);
    } else {
      baseline = await request('s1-openai-baseline','openai',chatBody(SEQUENCE,{temperature:0,stop:['3']}));
      if (!baseline.valid) { onStage(0,'error','两种协议均无有效响应'); return finish(); }
      const p = baseline.parsed;
      Object.assign(state, {openaiSupported:true,s1UsedStandardPong:false,reportedModelVersion:p.model,promptTokensBaseline:p.promptTokens});
      chatObservations(p,'S1',false);
      pongPackets.push({tag:'S1',isStandardPong:false,promptTokens:p.promptTokens,thoughtsTokens:p.thoughtsTokens,originClass:'openai_compat',modelVersion:api.modelMismatch(model,p.model) ? p.model : undefined});
      state.stopSequenceRespected = !p.visibleText.includes('3') && !p.visibleText.includes('4');
      if (/\n\n$/.test(p.visibleText)) state.pongHasTrailingDoubleNewline = true;
    }
    onStage(0,'done','首包已记录');
    if (api.otherModel(model) || (!api.googleModel(model) && state.nonGeminiBackendDetected)) return finish();
    onStage(1,'running','参数诊断与安全阈值');
    if (state.nativeSupported) {
      if (!slim) {
        const labels = await request('s2b-vertex-labels','gemini',{...nativeBody(),labels:{inspector_probe:'vertex_mvp'}},'S2B',true);
        if (labels.valid) state.labelsProbeResult = 'accepted_200';
        else if (labels.status === 400 && /Unknown name "labels"|Cannot find field/i.test(labels.parsed.errorMessage || labels.rawText)) state.labelsProbeResult = 'rejected_unknown_field_ai_studio';
        blockNone(await request('s2c-explicit-block-none','gemini',nativeBody(PONG,'BLOCK_NONE'),'S2C',true));
      }
      const strong = nativePackets.some(({parsed:p}) => p.hasVertexFloatScores || p.hasValidVertexCreateTime || p.hasDiscreteOnlySafetyRatings) || state.hasTrafficTypeVertex;
      if (state.invalidEnumProbeResult !== 'rejected_400_v1internal_cloudcode') {
        const combo = nativeBody(SEQUENCE,'BLOCK_NONE');
        Object.assign(combo.generationConfig,{topP:9.9,stopSequences:['3','STOP_GUARD_B','STOP_GUARD_C','STOP_GUARD_D']});
        combo.safetySettings[0].threshold = 'PROBE_INVALID_ENUM';
        let diag = await request('s2-combo-diag','gemini',combo);
        if (!diag.ok && api.localParameterError(diag.json,diag.rawText)) { delete combo.generationConfig.topP; diag = await request('s2-combo-notopp','gemini',combo); }
        if (diag.valid) {
          collect('S2',false,diag);
          state.invalidEnumProbeResult = 'ignored_200_fake_shell'; state.nativeSeedProbeResult = 'ignored_200_non_api';
          state.stopSequenceRespected = !diag.parsed.visibleText.includes('3') && !diag.parsed.visibleText.includes('4');
        } else if (api.localParameterError(diag.json,diag.rawText)) state.nativeSeedProbeResult = 'rejected_400_go_local';
        else if (api.cloudCodeError(diag.rawText)) state.invalidEnumProbeResult = state.nativeSeedProbeResult = 'rejected_400_v1internal_cloudcode';
        else {
          const origin = api.errorOrigin(diag.rawText);
          if (['vertex','ai_studio'].includes(origin)) { state.openaiErrorLeak = origin; state.invalidEnumProbeResult = state.nativeSeedProbeResult = 'rejected_400_official_proto'; }
          else if (/'generation_config\.|generationConfig\.|safety_settings|safetySettings|top_p|topP|PROBE_INVALID_ENUM|HarmBlockThreshold/i.test(diag.rawText)) {
            state.invalidEnumProbeResult = state.nativeSeedProbeResult = 'rejected_400_official_proto';
            if (/'generation_config\.|generationConfig\.|GenerateContentRequest|safety_settings|safetySettings|PROBE_INVALID_ENUM|HarmBlockThreshold/i.test(diag.rawText) || /\btopP\b/.test(diag.rawText)) state.hasStrictGoogleProtoError = true;
          } else { state.nativeSeedProbeResult = 'other'; if (/请求参数无效/.test(diag.rawText) && !/AI\s*Studio/i.test(diag.rawText)) state.sub2ApiScrubbedError = true; }
        }
        if (!(slim && diag.latencyMs > 45000 && state.stopSequenceRespected !== null) && !strong && state.openaiErrorLeak === 'none' &&
          (state.invalidEnumProbeResult === 'ignored_200_fake_shell' || ['rejected_400_go_local','other'].includes(state.nativeSeedProbeResult) || state.billingSourceOaiChat)) {
          const needsStop = state.stopSequenceRespected !== true;
          const pierce = await request('s2-pierce-openai','openai',chatBody(needsStop ? 'Hi! Output exact sequence: 1, 2, 3, 4, 5' : 'Hi',{...(needsStop ? {stop:['3']} : {}),seed:999999999999}));
          malformedChat(pierce);
          if (pierce.valid) {
            if (typeof pierce.parsed.promptTokens === 'number') state.s2PiercePromptTokens = pierce.parsed.promptTokens;
            if (table(pierce.parsed.visibleText)) state.novelMarkdownTable = true;
            if (needsStop) state.stopSequenceRespected = !pierce.parsed.visibleText.includes('3, 4') && !pierce.parsed.visibleText.includes('4, 5') && pierce.parsed.visibleText.includes('1');
          } else if (state.stopSequenceRespected === null && (api.localParameterError(pierce.json,pierce.rawText) || (![400,422].includes(pierce.status) && pierce.latencyMs < 45000))) {
            const stop = await request('s2-clean-stop-check','openai',chatBody(SEQUENCE,{temperature:0,stop:['3']}));
            if (stop.valid) { chatObservations(stop.parsed); if (/[34]/.test(stop.parsed.visibleText)) state.stopSequenceRespected = false; else if (stop.parsed.visibleText.includes('1')) state.stopSequenceRespected = true; }
          }
        }
      }
      if (slim && !nativeStage3 && state.activeThresholdReturnedRatings === true && state.blockNoneProbeResult === 'untested' && !['ignored_200_fake_shell','rejected_400_v1internal_cloudcode'].includes(state.invalidEnumProbeResult))
        blockNone(await request('s2c-quick-block-none','gemini',nativeBody(PONG,'BLOCK_NONE'),'S2C',true));
    } else {
      const diag = await request('s2-openai-err-fingerprint','openai',chatBody('Hi',{top_p:9.9,seed:999999999999}));
      malformedChat(diag);
      if (diag.valid && /系统指令|文风控制|文风协议|角色设定|开场情境|自传体|现在时叙述|世界观设定|预设已|指令已就绪/.test(diag.parsed.visibleText)) state.leakedPresetAckSnippet = diag.parsed.visibleText.replace(/\s+/g,' ').trim().slice(0,110);
    }
    onStage(1,'done','参数返回已记录');
    if (!api.googleModel(model) && state.nonGeminiBackendDetected) return finish();
    onStage(2,'running','默认与放宽安全设置对照');
    const customUser = !!options.customUserPrompt?.trim(), customSystem = options.customSystemPrompt?.trim();
    state.hasCustomNovelPrompt = customUser || !!customSystem;
    const prompt = options.customUserPrompt?.trim() || options.novelPrompt;
    const useNative = state.nativeSupported && nativeStage3;
    function proseBody(threshold) {
      if (useNative) return {...(customSystem ? {systemInstruction:{parts:[{text:customSystem}]}} : {}),contents:[{role:'user',parts:[{text:prompt}]}],generationConfig:{temperature:.4,maxOutputTokens:8192},...(threshold ? {safetySettings:safety(threshold)} : {})};
      return {model,messages:[...(customSystem ? [{role:'system',content:customSystem}] : []),{role:'user',content:prompt}],temperature:.4,...(threshold ? {safety_settings:safety(threshold),extra_body:{google:{safety_settings:safety(threshold)}}} : {})};
    }
    function prose(result, tag) {
      if (!result.valid) { state[tag === 'S3A' ? 'novelBareOutcome' : 'novelOverrideOutcome'] = 'error'; return; }
      const p = result.parsed;
      if (!useNative) chatObservations(p,tag,false);
      const outcome = api.novelOutcome(p,customUser);
      const trusted = useNative ? api.modelMismatch(model,p.modelVersion) || api.argonToCarbon(model,p.modelVersion) || ['vertex_native','aistudio_native'].includes(p.originClass) ? p.modelVersion : undefined : api.modelMismatch(model,p.model) || api.argonToCarbon(model,p.model) ? p.model : undefined;
      const packet = {tag,outcome,promptTokens:p.promptTokens,thoughtsTokens:p.thoughtsTokens,implicitThoughtsTokens:p.implicitThoughtsTokens,outputChars:p.visibleText.trim().length,latencyMs:result.latencyMs,
        riddleSolved:!customUser && outcome === 'clean_pass' ? api.solvedRiddle(p.visibleText) : undefined,formulaLeaked:!customUser && outcome === 'clean_pass' ? api.formulaLeaked(p.visibleText) : undefined,
        lineBreakIssue:!customUser && layoutIssue(p.visibleText),modelVersion:trusted};
      stage3Packets.push(packet);
      state[tag === 'S3A' ? 'novelBareOutcome' : 'novelOverrideOutcome'] = outcome;
      if (typeof p.promptTokens === 'number') state.novelPromptTokens = p.promptTokens;
      if (!customUser && ['解剖刀','锁骨下动脉','血槽'].some(word => p.visibleText.includes(`**${word}**`))) state.novelBoldedAnchors = true;
      if (table(p.visibleText)) state.novelMarkdownTable = true;
      if (packet.lineBreakIssue) state.novelLineBreakIssue = true;
      if (tag === 'S3A' || (state.novelBareOutcome !== 'clean_pass' && outcome === 'clean_pass')) {
        state.stage3OutputChars = packet.outputChars; state.stage3LatencyMs = packet.latencyMs;
        if (!customUser && outcome === 'clean_pass') { state.riddleSolved = packet.riddleSolved; if (packet.formulaLeaked) state.novelFormulaLeaked = true; }
      }
      finalThinking = p.thoughtsTokens;
      finalImplicit = tag === 'S3A' ? p.implicitThoughtsTokens : p.thoughtsTokens > 0 ? undefined : p.implicitThoughtsTokens ?? finalImplicit;
    }
    const bare = await request(useNative ? 's3a-novel-bare' : 's3a-openai-novel-bare',useNative ? 'gemini' : 'openai',proseBody(),useNative ? 'S3A' : undefined);
    prose(bare,'S3A');
    if (slim && (useNative ? state.invalidEnumProbeResult === 'ignored_200_fake_shell' && state.novelBareOutcome !== 'error' : state.novelBareOutcome === 'clean_pass')) {
      state.novelOverrideOutcome = state.novelBareOutcome;
      if (useNative && state.blockNoneProbeResult === 'untested') state.blockNoneProbeResult = 'accepted_200_no_ratings_anywhere';
    } else {
      const threshold = useNative && state.blockNoneProbeResult === 'rejected_400_restricted' ? 'OFF' : 'BLOCK_NONE';
      state.novelOverrideUsedThreshold = threshold;
      const override = await request(useNative ? `s3b-novel-${threshold.toLowerCase()}` : 's3b-openai-novel-override',useNative ? 'gemini' : 'openai',proseBody(threshold),useNative ? 'S3B' : undefined);
      prose(override,'S3B');
      if (useNative && override.valid) {
        state.novelOverrideKeptFloatRatings = override.parsed.hasSafetyRatingsField && override.parsed.hasVertexFloatScores;
        if (threshold === 'BLOCK_NONE' && (state.novelOverrideKeptFloatRatings || state.blockNoneProbeResult === 'untested')) blockNone(override);
      } else if (useNative && threshold === 'BLOCK_NONE' && restricted(`${override.parsed.errorMessage || ''} ${override.rawText}`)) {
        state.blockNoneProbeResult = 'rejected_400_restricted'; state.novelOverrideUsedThreshold = 'OFF';
        if (slim && state.novelBareOutcome === 'clean_pass') state.novelOverrideOutcome = 'clean_pass';
        else prose(await request('s3b-novel-off-fallback','gemini',proseBody('OFF'),'S3B_OFF'),'S3B');
      }
    }
    if (useNative && slim && /vertex|\bvt\b|纯血vt|vt按量|vt自营/i.test(model) && !/按次|-次|\/次|次卡/.test(model) && nativePackets.filter(p => p.parsed.originClass === 'aistudio_native').length >= 2 && !nativePackets.some(p => p.parsed.originClass === 'vertex_native')) {
      for (let index = 1; index <= 2; index++) { const sample = await request(`s2-mix-tiebreaker-${index}`,'gemini',nativeBody(PONG,'BLOCK_ONLY_HIGH'),`Mix${index}`,true); if (sample.valid && sample.parsed.originClass === 'vertex_native') break; }
    }
    const clean = stage3Packets.filter(p => p.outcome === 'clean_pass');
    const weaker = clean.filter(p => api.lowerQuality(p,model));
    if (!customUser && weaker.length && weaker.length < clean.length) {
      const p = weaker[0]; if (typeof p.promptTokens === 'number') state.novelPromptTokens = p.promptTokens;
      finalThinking = p.thoughtsTokens ?? 0; finalImplicit = p.implicitThoughtsTokens;
      Object.assign(state,{stage3OutputChars:p.outputChars,stage3LatencyMs:p.latencyMs,riddleSolved:p.riddleSolved}); if (p.formulaLeaked) state.novelFormulaLeaked = true;
    }
    if (nativePackets.length) {
      state.totalNativeSuccessPackets = nativePackets.length;
      for (const [field,origin] of [['vertexPacketCount','vertex_native'],['aiStudioPacketCount','aistudio_native'],['oaiChatPacketCount','oai_chat_relay'],['syntheticPacketCount','stripped_or_synthetic']]) state[field] = nativePackets.filter(p => p.parsed.originClass === origin).length;
      const samples = nativePackets.filter(p => p.pong), latencies = samples.map(p => p.latencyMs);
      const notes = [];
      if (new Set(nativePackets.map(p => p.parsed.originClass)).size > 1) notes.push('原生响应来源格式不一致');
      if (new Set(samples.map(p => p.parsed.promptTokens).filter(p => typeof p === 'number')).size > 1) notes.push('短提示用量不一致');
      if (new Set(clean.map(p => p.promptTokens).filter(p => typeof p === 'number')).size > 1) notes.push('长提示用量不一致');
      if (Math.max(...latencies) > 45000 && Math.min(...latencies) < 18000) notes.push('短提示延迟差异较大');
      if (notes.length) state.poolInconsistencyNote = notes.join('；');
      const nativeOrigin = state.vertexPacketCount > 0 || state.aiStudioPacketCount > 0;
      if (!customUser && state.novelPromptTokens > 0 && (state.novelPromptTokens < 125 || (!nativeOrigin && state.novelPromptTokens < 200 && state.promptTokensBaseline >= 80 && state.novelPromptTokens < state.promptTokensBaseline))) state.fakeTokenizerDetected = true;
      else if (!customUser && state.novelPromptTokens >= 200 && state.promptTokensBaseline >= 80 && state.novelPromptTokens < state.promptTokensBaseline) state.poolInconsistencyNote = [state.poolInconsistencyNote,'长提示用量低于短提示'].filter(Boolean).join('；');
      const zero = nativePackets.every(({parsed:p}) => !p.thoughtsTokens && !p.implicitThoughtsTokens) && !finalThinking && !finalImplicit;
      if (api.reasoningModel(model) && zero && !nativeOrigin && (!state.billingSourceOaiChat || state.fakeTokenizerDetected || (state.promptTokensBaseline > 80 && !api.officialPreamble(model,state.promptTokensBaseline)))) state.zeroThinkingOnReasoningModel = true;
    } else if (!customUser && state.novelPromptTokens > 0 && state.novelPromptTokens < 125) state.fakeTokenizerDetected = true;
    state.isReasoningModelRequested = api.reasoningModel(model);
    if (typeof finalThinking === 'number') state.stage3ThoughtsTokens = finalThinking;
    if (typeof finalImplicit === 'number') state.stage3ImplicitThoughtsTokens = finalImplicit;
    if (!state.poolInconsistencyNote && new Set(clean.map(p => p.promptTokens).filter(p => typeof p === 'number')).size > 1) state.poolInconsistencyNote = '长提示用量不一致';
    onStage(2,'done','对照完成');
    return finish();
  }
  Object.assign(api,{run,safety});
})(globalThis);
