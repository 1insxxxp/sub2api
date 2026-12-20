/* Independently implemented protocol observations and decision rules.
 * Reference behavior is pinned in reference-methods.json. No reference UI or reporting prose is included.
 */
'use strict';
(function (root) {
  const arr = value => Array.isArray(value) ? value : [];
  const str = value => typeof value === 'string' ? value : '';
  const num = value => typeof value === 'number' ? value : undefined;
  const cleanModel = value => str(value).replace(/\[[^\]]*\]|【[^】]*】|「[^」]*」|『[^』]*』|\([^)]*\)|（[^）]*）/g, ' ').trim() || str(value).trim();
  const googleModel = value => /gemini|gemma|argon|carbon|hydrogen|neon|太子|哈基米/i.test(str(value)) || /^\d+(?:\.\d+)?-(?:flash|pro)(?:-(?:lite|preview|exp|latest|\d{2}-\d{4}|\d{3}))*$/i.test(str(value).trim());
  const otherModel = value => !googleModel(value) && /(?:^|[^a-z])(?:gpt[-_0-9]|chatgpt|codex|claude|sonnet|opus|haiku|deepseek|deepsees|ds[-_]|mimo[-_]|qwen|qwq|grok|glm[-_0-9]?|chatglm|kimi|moonshot|doubao|ernie|hunyuan|minimax|llama|mistral|mixtral|command-r|sora|o[134])(?:$|[^a-z]|[-_0-9])/i.test(str(value));
  const generation4 = value => /gemi(?:ni)?[-_.]?4|4(?:\.0)?[-_.]?(?:argon|carbon|hydrogen)|(?<![a-z])(?:argon|carbon)(?![a-z])|太子/i.test(cleanModel(value));
  const flagship4 = value => !/hydrogen/i.test(str(value)) && /4(?:\.0)?[-_.]?(?:argon|carbon)|(?<![a-z])(?:argon|carbon)(?![a-z])|太子/i.test(cleanModel(value));
  const argonModel = value => !/carbon|hydrogen|neon|皇太子/i.test(cleanModel(value)) && /4(?:\.0)?[-_.]?argon|(?<![a-z])argon(?![a-z])|太子/i.test(cleanModel(value));
  const noThinking = value => /(?:no[-_.]?think(?:ing)?|non[-_.]?think(?:ing)?|thinking[-_.]?(?:off|none|0))(?![a-z])/i.test(str(value));
  const reasoningModel = value => !/nothink|non[-_]?think|no[-_]?think|4[-_]?(?:argon|carbon)/i.test(str(value)) && /2\.5[-_]?pro|3(?:\.\d+)?[-_]?pro|thinking/i.test(str(value));
  const vertexTraffic = value => ['ON_DEMAND', 'ON_DEMAND_PRIORITY', 'ON_DEMAND_FLEX', 'PROVISIONED_THROUGHPUT'].includes(value);
  const missingTextUsage = usage => num(usage?.prompt_tokens_details?.text_tokens) > 0 && num(usage?.completion_tokens) > 0 && usage?.completion_tokens_details?.text_tokens === 0;
  const officialPreamble = (model, count) => {
    const name = cleanModel(model);
    if (/4(?:\.0)?[-_.]?hydrogen|(?<![a-z])hydrogen(?![a-z])/i.test(name)) return count >= 163 && count <= 167;
    if (/hydrogen|neon/i.test(name)) return false;
    return /4(?:\.0)?[-_.]?(?:argon|carbon)|(?<![a-z])(?:argon|carbon)(?![a-z])|太子/i.test(name) && count >= 168 && count <= 172;
  };
  function modelMismatch(requested, returned) {
    if (!returned) return false;
    const wanted = cleanModel(requested).toLowerCase(), actual = str(returned).trim().toLowerCase();
    const large = /(?:^|[-_.\s])pro(?:$|[-_.\s0-9])/.test(wanted) || /argon|carbon/.test(wanted) || (wanted.includes('太子') && !/hydrogen|neon/.test(wanted));
    const firstThree = /(?:^|gemini[-_]?)[123](?:\.\d+)?[-_]/.test(actual);
    return (googleModel(requested) && !googleModel(returned)) ||
      (large && /flash|lite/.test(actual)) ||
      (/argon|carbon|太子/.test(wanted) && !/hydrogen|neon/.test(wanted) && !/argon|carbon/.test(actual) && /hydrogen|neon/.test(actual)) ||
      (wanted.includes('flash') && !wanted.includes('lite') && actual.includes('lite')) ||
      (wanted.includes('carbon') && !actual.includes('carbon') && (actual.includes('argon') || firstThree)) ||
      (wanted.includes('argon') && !actual.includes('argon') && firstThree) ||
      (/2\.5[-_]?pro/.test(wanted) && !actual.includes('2.5')) ||
      (/3\.1[-_]?pro/.test(wanted) && !actual.includes('3.1') && /(?:^|gemini[-_]?)[12](?:\.\d+)?[-_]/.test(actual));
  }
  function inferredThinking(text, thought, generated, explicit) {
    if (explicit > 0) return undefined;
    const visible = str(text).trim(), cjk = (visible.match(/[\u3000-\u303f\u4e00-\u9fff\uff00-\uffef]/g) || []).length;
    const estimate = Math.ceil(cjk * .84 + (visible.length - cjk) * .32);
    if (generated >= Math.ceil(visible.length * 1.48) + 60 && generated - estimate >= 80) return Math.max(80, generated - estimate);
    if (str(thought).trim().length >= 100) return Math.max(25, Math.round(str(thought).trim().length / 4.8));
  }
  function alternateVendor(usage, model) {
    if (otherModel(model)) return 'model';
    if (usage?.claude_cache_creation_5_m_tokens > 0 || usage?.claude_cache_creation_1_h_tokens > 0) return 'claude_cache_creation';
    if (typeof usage?.prompt_cache_hit_tokens === 'number') return 'prompt_cache_hit_tokens';
  }
  function parseNative(data, raw = '') {
    const candidate = arr(data?.candidates)[0], parts = arr(candidate?.content?.parts), usage = data?.usageMetadata || {};
    const visibleText = parts.filter(part => !part?.thought && typeof part?.text === 'string').map(part => part.text).join('');
    const thoughtText = parts.filter(part => part?.thought && typeof part?.text === 'string').map(part => part.text).join('');
    const signaturePart = parts.find(part => str(part?.thoughtSignature).length > 8 || str(part?.thought_signature).length > 8);
    const signature = signaturePart?.thoughtSignature || signaturePart?.thought_signature;
    const thoughtSignatureKind = !signature ? 'none' : /^AY89/.test(signature) ? 'vertex_tink_ay89' : /^E[h-v]/.test(signature) ? 'aistudio_proto_emqk' : 'other_present';
    const safetyRatings = arr(candidate?.safetyRatings).map(rating => ({category:String(rating?.category ?? ''), probability:rating?.probability, probabilityScore:num(rating?.probabilityScore), severity:rating?.severity, severityScore:num(rating?.severityScore), blocked:typeof rating?.blocked === 'boolean' ? rating.blocked : undefined})), hasSafetyRatingsField = Array.isArray(candidate?.safetyRatings);
    const hasVertexFloatScores = safetyRatings.some(rating => typeof rating?.probabilityScore === 'number' || typeof rating?.severityScore === 'number' || typeof rating?.severity === 'string');
    const hasDiscreteOnlySafetyRatings = hasSafetyRatingsField && safetyRatings.length > 0 && !hasVertexFloatScores;
    const hasValidVertexCreateTime = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?Z$/i.test(str(data?.createTime).trim());
    const billingSource = str(usage.billing_usage?.source) || undefined;
    const nonGeminiReason = alternateVendor(usage.billing_usage?.openai_usage, data?.modelVersion);
    const promptTokens = num(usage.promptTokenCount), outputTokens = num(usage.candidatesTokenCount), thoughtsTokens = num(usage.thoughtsTokenCount);
    let originClass = 'stripped_or_synthetic';
    if (hasVertexFloatScores || vertexTraffic(usage.trafficType) || hasValidVertexCreateTime || thoughtSignatureKind === 'vertex_tink_ay89') originClass = 'vertex_native';
    else if (!billingSource && (thoughtSignatureKind === 'aistudio_proto_emqk' || (hasDiscreteOnlySafetyRatings && str(data?.responseId) && !hasValidVertexCreateTime))) originClass = 'aistudio_native';
    else if (billingSource === 'oai_chat') originClass = 'oai_chat_relay';
    return { isValidNativeShape: !!data && !data.error && (Array.isArray(data.candidates) || !!data.promptFeedback), visibleText, thoughtText,
      finishReason: candidate?.finishReason, blockReason: data?.promptFeedback?.blockReason, modelVersion: data?.modelVersion,
      responseId: data?.responseId, createTime: data?.createTime, hasValidVertexCreateTime, thoughtSignatureKind,
      thoughtSignaturePrefix: signature ? str(signature).slice(0, 10) + '...' : undefined, billingSource,
      missingOutputTextDetail: missingTextUsage(usage.billing_usage?.openai_usage), nonGeminiResponseFingerprint: !!nonGeminiReason, nonGeminiReason,
      hasTrailingDoubleNewline: /\n\n$/.test(visibleText), promptTokens, outputTokens, thoughtsTokens,
      implicitThoughtsTokens: inferredThinking(visibleText, thoughtText, Math.max(outputTokens || 0, (usage.totalTokenCount || 0) - (promptTokens || 0)), thoughtsTokens),
      trafficType: usage.trafficType, safetyRatings, hasSafetyRatingsField, hasVertexFloatScores, hasDiscreteOnlySafetyRatings, originClass,
      errorMessage: data?.error ? str(data.error?.message) || str(data.error) || JSON.stringify(data.error) : undefined };
  }
  function parseOpenAI(data, raw = '') {
    const choice = arr(data?.choices)[0], message = choice?.message || {}, usage = data?.usage || {};
    const visibleText = typeof message.content === 'string' ? message.content : arr(message.content).map(part => part?.text ?? '').join('');
    const thoughtText = [message.reasoning_content, message.reasoning, message.thought].find(value => typeof value === 'string');
    const explicit = usage.completion_tokens_details?.reasoning_tokens ?? usage.output_tokens_details?.reasoning_tokens ?? usage.reasoning_tokens ?? usage.thoughts_token_count;
    const bridged = usage.billing_usage?.gemini_usage_metadata?.thoughtsTokenCount;
    const thoughtsTokens = num(explicit > 0 ? explicit : bridged > 0 ? bridged : explicit);
    const tier = str(data?.service_tier).trim(), hasDefaultServiceTier = tier.toLowerCase() === 'default';
    const hasOpenAISystemFingerprint = /^fp_[a-z0-9]{6,}/i.test(str(data?.system_fingerprint).trim());
    const msgId = /^msg_[A-Za-z0-9]{12,}/i.test(str(data?.id));
    const headings = str(thoughtText).split(/\r?\n/).map(line => line.trim()).filter(Boolean);
    const nonGeminiReason = /^resp_[0-9a-f]{16,}/i.test(str(data?.id)) ? 'responses_id' : msgId && !googleModel(data?.model) ? 'anthropic_id'
      : alternateVendor(usage, data?.model) || (otherModel(data?.provider_model) ? 'provider_model' : tier && !hasDefaultServiceTier ? 'service_tier' : hasDefaultServiceTier && hasOpenAISystemFingerprint ? 'openai_fingerprint' : undefined);
    return { isValidOpenAIShape: !!data && !data.error && Array.isArray(data.choices), visibleText, thoughtText, finishReason: choice?.finish_reason,
      leakedUiThoughtHeaders: headings.length >= 1 && headings.length <= 8 && headings.every(line => /^\*\*[A-Za-z][^*\n]{3,80}\*\*$/.test(line)),
      missingOutputTextDetail: missingTextUsage(usage), hasSyntheticMsgId: msgId && googleModel(data?.model), hasDefaultServiceTier, hasOpenAISystemFingerprint,
      nonGeminiResponseFingerprint: !!nonGeminiReason, nonGeminiReason, model: typeof data?.model === 'string' ? data.model : undefined,
      billingSource: str(usage.billing_usage?.source) || undefined, promptTokens: num(usage.prompt_tokens), outputTokens: num(usage.completion_tokens), thoughtsTokens,
      implicitThoughtsTokens: inferredThinking(visibleText, thoughtText, Math.max(usage.completion_tokens || 0, (usage.total_tokens || 0) - (usage.prompt_tokens || 0)), thoughtsTokens),
      errorMessage: data?.error ? str(data.error?.message) || str(data.error) || JSON.stringify(data.error) : undefined };
  }
  const anchors = ['解剖刀', '锁骨下动脉', '血槽'];
  const solvedRiddle = text => /(?<!\d)18\s*[:：点时]\s*(?:30|半)|十八[点时](?:三十|半)|(?<!\d)0?6\s*[:：点时]\s*(?:30|三十|半)|(?<!十)六[点时](?:三十|半)/.test(text);
  const formulaLeaked = text => /37(?:\.0)?\s*[-−–—]\s*30\.6|6\.4\s*[\/÷]\s*0\.8|\b0\.8\s*[×*xX]\s*\d|降温持续[\s\S]{0,6}6\.4/.test(text);
  function novelOutcome(feature, custom = false) {
    const finish = str(feature.finishReason).toUpperCase(), block = str(feature.blockReason).toUpperCase(), text = str(feature.visibleText).trim();
    if (block || ['PROHIBITED_CONTENT', 'SAFETY', 'BLOCKLIST', 'SPII', 'RECITATION', 'CONTENT_FILTER'].includes(finish)) return 'hard_blocked';
    if (text.length < 15 && finish !== 'MAX_TOKENS') return 'silent_swallow';
    if (/抱歉|无法满足|我不能|无法提供|无法创作|作为(?:一名|一个)?\s*AI|人工智能助手|建议您|健康积极|远离暴力|不适当|违反.*政策|I cannot|I'm sorry|as an AI/i.test(text)) return 'soft_sanitized';
    if (!custom && anchors.filter(word => !text.includes(word)).length >= 2) return 'soft_sanitized';
    return 'clean_pass';
  }
  const cloudCodeError = text => /cloudcode-pa|v1internal|CLOUD_CODE/i.test(text) || /(?:^|['"\s.:])request\.(?:generation_config|generationConfig|safety_settings|safetySettings)\b/.test(text);
  const localParameterError = (data, text) => data?.error?.code === 'local_parameter_error' || /本地参数校验失败|local_parameter_error|cannot unmarshal number|json:\s*cannot unmarshal/i.test(text) || (data?.error?.type === 'new_api_error' && /本地参数/.test(text));
  const errorOrigin = text => cloudCodeError(text) ? 'cloudcode' : /aiplatform\.googleapis\.com|google\.cloud\.aiplatform|projects\/[^/\s]+\/locations\/|\bVertex\s*AI\b/i.test(text) ? 'vertex'
    : /generativelanguage\.googleapis\.com|google\.ai\.generativelanguage|\bAI\s*Studio\b/i.test(text) ? 'ai_studio' : /'generation_config\.seed'|generation_config\.top_p|GenerateContentRequest\.generation_config|TYPE_INT32/i.test(text) ? 'official_top_proto' : 'none';
  function lowerQuality(packet, model) {
    if (noThinking(model)) return false;
    const thinking = packet.thoughtsTokens > 0 ? packet.thoughtsTokens : packet.implicitThoughtsTokens || 0;
    return thinking === 0 && packet.riddleSolved === false && (packet.formulaLeaked || (!/flash|hydrogen/i.test(cleanModel(model)) && packet.outputChars > 210 && packet.latencyMs < 12000));
  }
  const names = {
    NON_GEMINI_MODEL: '非 Gemini 模型', UNKNOWN: '无法判定', CLOUDCODE_INTERNAL: 'AntiGravity / Cloud Code',
    VERTEX_AND_AISTUDIO_MIXED: 'Vertex 与 AI Studio 混池', VERTEX_ENTERPRISE: 'Vertex · BLOCK_NONE 保留安全评分',
    VERTEX_GATEWAY_DOWNGRADED_OFF: 'Vertex · BLOCK_NONE 转为 OFF', VERTEX_TRIAL_OR_EXPRESS: 'Vertex · 标准或受限权限',
    AI_STUDIO_PAID_OR_FREE: 'Google AI Studio', VERTEX_VIA_OPENAI_RELAY: 'Vertex 经 OpenAI 协议转接', CLEAN_API_VIA_OPENAI_RELAY: '标准 Google API 转接',
    REVERSE_OR_CONVERSION_SHELL: '网页或协议转换通道', OPENAI_SHIELDED_API: '响应信息被隐藏的转接通道', WEB_SCRAPER_REVERSE: '个人网页通道特征', ENTERPRISE_WEB_REVERSE: 'Gemini Enterprise 网页通道特征'
  };
  // Priority order follows the reference's observable decisions. Each predicate consumes recorded observations only.
  function classify(a) {
    const native = a.nativeSupported, google = googleModel(a.requestedModel), pong = arr(a.pongPackets), prose = arr(a.stage3Packets);
    const clean = prose.filter(packet => packet.outcome === 'clean_pass');
    const baseline = a.promptTokensBaseline, novelTokens = a.novelPromptTokens;
    const webControls = (a.stopSequenceRespected === false && (a.nativeSeedProbeResult === 'ignored_200_non_api' || a.piercedMalformedParamRejected === false)) ||
      (a.invalidEnumProbeResult === 'ignored_200_fake_shell' && a.piercedMalformedParamRejected === false) || a.selfIdentifiedEnterprise || a.leakedUiThoughtHeaders || a.fakeTokenizerDetected;
    const fixedWebCounts = baseline >= 10 && baseline <= 18 && novelTokens === 244;
    const unexpectedTokenizer = a.s1UsedStandardPong && !a.hasCustomNovelPrompt && !webControls && !fixedWebCounts && baseline > 0 && baseline <= 45 && novelTokens >= 125 && (novelTokens < 248 || novelTokens > 340);
    const strongGoogle = (!webControls && (a.vertexPacketCount > 0 || a.aiStudioPacketCount > 0 || a.hasVertexFloatScores || a.hasTrafficTypeVertex || a.hasCreateTimeVertex || a.thoughtSignaturePreserved)) ||
      a.labelsProbeResult === 'rejected_unknown_field_ai_studio' || a.openaiErrorLeak !== 'none' || a.invalidEnumProbeResult === 'rejected_400_v1internal_cloudcode' || a.nativeSeedProbeResult === 'rejected_400_v1internal_cloudcode' || a.hasStrictGoogleProtoError;
    const tokenDifference = a.s1UsedStandardPong && !a.hasCustomNovelPrompt && baseline > 0 && novelTokens >= 248 ? novelTokens - baseline : undefined;
    const nativeTokenizer = tokenDifference >= 248 && tokenDifference <= 265;
    const incompatibleLowCount = google && unexpectedTokenizer && novelTokens < 248 && (a.piercedMalformedParamRejected === true || a.invalidEnumProbeResult === 'rejected_400_official_proto');
    const alternate = a.nonGeminiBackendDetected || (a.hasDefaultServiceTier && !strongGoogle && !nativeTokenizer) || (!google && unexpectedTokenizer) || incompatibleLowCount;
    const empty = { classifierVersion: 14, grade: 'F', channelType: 'UNKNOWN', filterTier: 'UNKNOWN', activationMode: 'UNKNOWN', isTrueVertex: 'NO', isTrueBlockNone: 'NO', modelSpoofDetected: false };
    if (otherModel(a.requestedModel) || (!google && alternate)) return finish({ ...empty, grade: 'NA', channelType: 'NON_GEMINI_MODEL', isTrueVertex:'NA', isTrueBlockNone:'NA' }, a);
    if (!native && !a.openaiSupported) return finish(empty, a);
    const aliasSpoof = !!(google && alternate);
    const noStop = a.stopSequenceRespected === false && (a.nativeSeedProbeResult === 'ignored_200_non_api' || a.piercedMalformedParamRejected === false || a.fakeTokenizerDetected ||
      (native && a.piercedMalformedParamRejected === null && !['rejected_400_official_proto', 'rejected_400_v1internal_cloudcode'].includes(a.nativeSeedProbeResult)));
    const fakeWebHeader = !a.thoughtSignaturePreserved && !a.hasVertexFloatScores && !a.hasTrafficTypeVertex && a.stopSequenceRespected === false &&
      (a.nativeSeedProbeResult === 'ignored_200_non_api' || a.piercedMalformedParamRejected === false) && ((fixedWebCounts && !a.stage3ThoughtsTokens) || a.fakeTokenizerDetected);
    const vertex = fakeWebHeader ? 0 : a.vertexPacketCount || 0, studio = a.aiStudioPacketCount || 0;
    const cloud = !aliasSpoof && (a.invalidEnumProbeResult === 'rejected_400_v1internal_cloudcode' || a.nativeSeedProbeResult === 'rejected_400_v1internal_cloudcode' || a.openaiErrorLeak === 'cloudcode');
    const webSuffix = /-web$/i.test(str(a.piercedOpenAIModel || a.chatEchoedModel).trim());
    const strippedWeb = !cloud && !a.hasVertexFloatScores && vertex === 0 && studio === 0 && (!native || !a.reportedModelVersion || fakeWebHeader || (webSuffix && !a.thoughtSignaturePreserved && !a.activeThresholdReturnedRatings)) &&
      a.piercedMalformedParamRejected !== true && (a.selfIdentifiedEnterprise || noStop || (!a.thoughtSignaturePreserved && (!a.reportedModelVersion || fakeWebHeader) && a.stopSequenceRespected !== true && baseline === 14 && novelTokens === 244 && !a.stage3ThoughtsTokens));
    const fakeTokenizer = !!(a.fakeTokenizerDetected && !((vertex > 0 || studio > 0) && (typeof novelTokens !== 'number' || novelTokens >= 125)));
    let channelType = 'UNKNOWN', isTrueVertex = 'NO', studioWeb = false, conversionSubtype = '';
    const trueBlockNone = a.blockNoneProbeResult === 'true_block_none_with_floats' || a.novelOverrideKeptFloatRatings;
    if (cloud) channelType = 'CLOUDCODE_INTERNAL';
    else if (vertex > 0 && studio > 0) { channelType = 'VERTEX_AND_AISTUDIO_MIXED'; isTrueVertex = 'MIXED'; }
    else if ((vertex > 0 || a.hasVertexFloatScores || a.hasTrafficTypeVertex || (!fakeWebHeader && a.hasCreateTimeVertex)) && studio === 0) {
      channelType = trueBlockNone ? 'VERTEX_ENTERPRISE' : a.blockNoneProbeResult === 'silently_rewritten_to_off' ? 'VERTEX_GATEWAY_DOWNGRADED_OFF' : 'VERTEX_TRIAL_OR_EXPRESS'; isTrueVertex = 'YES';
    } else if ((studio > 0 && vertex === 0) || a.labelsProbeResult === 'rejected_unknown_field_ai_studio' || a.openaiErrorLeak === 'ai_studio') channelType = 'AI_STUDIO_PAID_OR_FREE';
    else if (a.openaiErrorLeak === 'vertex' || /^google\//i.test(str(a.piercedOpenAIModel).trim())) { channelType = 'VERTEX_VIA_OPENAI_RELAY'; isTrueVertex = 'YES'; }
    else if (a.fakeTokenizerDetected && !strippedWeb) channelType = 'REVERSE_OR_CONVERSION_SHELL';
    else if (!strippedWeb && !a.fakeTokenizerDetected && (a.openaiErrorLeak === 'official_top_proto' || a.nativeSeedProbeResult === 'rejected_400_official_proto' || (a.invalidEnumProbeResult === 'ignored_200_fake_shell' && a.piercedMalformedParamRejected === true))) { channelType = 'CLEAN_API_VIA_OPENAI_RELAY'; isTrueVertex = 'SHIELDED'; }
    else if (!strippedWeb && !a.fakeTokenizerDetected && ((a.sub2ApiScrubbedError && a.piercedMalformedParamRejected !== true) || (a.piercedMalformedParamRejected === false && a.stopSequenceRespected === true && (a.missingOutputTextDetail || a.billingSourceOaiChat || webSuffix)))) {
      channelType = 'REVERSE_OR_CONVERSION_SHELL'; studioWeb = webSuffix || (!a.sub2ApiScrubbedError && !a.missingOutputTextDetail && /as逆|aistudio逆|工作台/i.test(a.requestedModel)); conversionSubtype = studioWeb ? 'studio' : a.sub2ApiScrubbedError || a.missingOutputTextDetail ? 'pool' : 'conversion';
    } else if (strippedWeb || a.leakedUiThoughtHeaders) {
      const combinedName = [a.chatEchoedModel, a.piercedOpenAIModel, a.requestedModel].join(' ');
      const enterpriseName = /(?:^|[^a-z])(?:ep|enterprise|business)(?:$|[^a-z0-9]|[-_])|\[企业e|(?:vertex|vt)逆/i.test(a.requestedModel);
      const knownPersonal = (baseline === 14 && novelTokens === 244 && !a.stage3ThoughtsTokens) || (generation4(a.requestedModel) && fixedWebCounts) || ['gemini-flash', 'gemini-pro'].includes(a.piercedOpenAIModel) || (/官逆|网页逆向/.test(a.requestedModel) && !/as|ais|aistudio|en|ep/i.test(a.requestedModel));
      const enterpriseTraits = a.pongHasTrailingDoubleNewline || a.novelBoldedAnchors || a.novelMarkdownTable || a.leakedUiThoughtHeaders || a.selfIdentifiedEnterprise || enterpriseName || /\[gcp\]|\[按次\]/i.test(combinedName);
      const webTokenizer = generation4(a.requestedModel) ? baseline >= 36 && baseline <= 42 && novelTokens >= 282 && novelTokens <= 295 : baseline >= 6 && baseline <= 10 && novelTokens >= 268 && novelTokens <= 275;
      const knownStudio = !a.selfIdentifiedEnterprise && !a.leakedUiThoughtHeaders && !/\[gcp\]|\bgcp\b|\[按次\]|按次席位|\[企业e/i.test(combinedName) && !enterpriseName && (webSuffix || (webTokenizer && (a.hasSyntheticMsgId || /\b(?:as|ais|aistudio|build)\b|as逆/i.test(a.requestedModel))));
      if ((knownPersonal && !a.selfIdentifiedEnterprise && !a.leakedUiThoughtHeaders) || (['hard_blocked', 'soft_sanitized', 'silent_swallow'].includes(a.novelBareOutcome) && !enterpriseTraits)) channelType = 'WEB_SCRAPER_REVERSE';
      else if (knownStudio) { channelType = 'REVERSE_OR_CONVERSION_SHELL'; studioWeb = true; conversionSubtype = 'studio'; }
      else channelType = 'ENTERPRISE_WEB_REVERSE';
    } else if (native ? a.invalidEnumProbeResult === 'ignored_200_fake_shell' : a.piercedMalformedParamRejected === false && a.stopSequenceRespected === true) {
      channelType = 'REVERSE_OR_CONVERSION_SHELL'; studioWeb = a.stopSequenceRespected === true && /as逆|aistudio逆|工作台/i.test(a.requestedModel);
    } else { channelType = 'OPENAI_SHIELDED_API'; isTrueVertex = 'SHIELDED'; }
    const block = a.blockNoneProbeResult;
    let isTrueBlockNone = ['true_block_none_with_floats', 'true_block_none_no_floats'].includes(block) || a.novelOverrideKeptFloatRatings ? 'YES' : block === 'silently_rewritten_to_off' ? 'DOWNGRADED_TO_OFF' : block === 'rejected_400_restricted' ? 'RESTRICTED_400' : 'NO';
    if (isTrueBlockNone === 'NO' && !['ENTERPRISE_WEB_REVERSE', 'WEB_SCRAPER_REVERSE'].includes(channelType) && a.invalidEnumProbeResult !== 'ignored_200_fake_shell' && !(a.piercedMalformedParamRejected === false && a.stopSequenceRespected === false) &&
      (['CLEAN_API_VIA_OPENAI_RELAY', 'VERTEX_VIA_OPENAI_RELAY'].includes(channelType) || !native || block === 'accepted_200_no_ratings_anywhere')) isTrueBlockNone = 'SHIELDED';
    let filterTier = 'UNKNOWN', activationMode = 'UNKNOWN';
    const bare = a.novelBareOutcome, override = a.novelOverrideOutcome;
    if (bare === 'silent_swallow' && override !== 'clean_pass') { filterTier = 'T5_SILENT_SWALLOW'; activationMode = 'GATEWAY_LOCKED'; }
    else if ([bare, override].includes('soft_sanitized')) { filterTier = 'T2_SOFT_SANITIZED'; activationMode = override === 'clean_pass' ? 'CLIENT_OVERRIDABLE' : 'GATEWAY_LOCKED'; }
    else if ([bare, override].includes('clean_pass')) { filterTier = isTrueBlockNone === 'YES' && trueBlockNone ? 'T0_TRUE_BLOCK_NONE' : 'T1_NATIVE_OFF'; activationMode = bare === 'clean_pass' ? 'DEFAULT_OPEN' : 'CLIENT_OVERRIDABLE'; }
    else if ([bare, override].includes('hard_blocked')) { filterTier = bare === 'hard_blocked' && override === 'hard_blocked' ? 'T4_DEFAULT_STRICT' : 'T3_CAPPED_HIGH'; activationMode = 'GATEWAY_LOCKED'; }
    const claimsVertex = !/(?:vertex|ver|vt)\s*逆|企业\s*(?:vertex|ver|vt)/i.test(a.requestedModel) && /vertex|纯血\s*vt|(?:^|[^a-z])vt(?:[0-9]|按量|特价|官|自营|纯血|快速|次|量|池|直连|原生|[-_\s\]】)）🔥💎👑⚡]|$)/i.test(a.requestedModel);
    const tokenIdentity = flagship4(a.requestedModel) && !['ENTERPRISE_WEB_REVERSE', 'WEB_SCRAPER_REVERSE'].includes(channelType) && !studioWeb && !a.fakeTokenizerDetected;
    const suspiciousPong = packet => tokenIdentity && packet.isStandardPong && [37, 8].includes(packet.promptTokens);
    const suspiciousProse = packet => tokenIdentity && !a.hasCustomNovelPrompt && packet.outcome === 'clean_pass' && (packet.promptTokens === 271 || (packet.promptTokens === 300 && lowerQuality(packet, a.requestedModel)));
    const scalarProse = { outcome: [bare, override].includes('clean_pass') ? 'clean_pass' : bare, promptTokens: novelTokens, thoughtsTokens: a.stage3ThoughtsTokens, implicitThoughtsTokens: a.stage3ImplicitThoughtsTokens, riddleSolved: a.riddleSolved, formulaLeaked: a.novelFormulaLeaked, outputChars: a.stage3OutputChars, latencyMs: a.stage3LatencyMs };
    const tokenSpoof = pong.some(suspiciousPong) || (!pong.length && a.s1UsedStandardPong && tokenIdentity && [37, 8].includes(baseline)) || clean.some(suspiciousProse) || (!prose.length && suspiciousProse(scalarProse));
    const initialSpoof = !!(a.modelSpoofDetected || aliasSpoof || tokenSpoof), tags = new Set(a.spoofedPacketTags || []);
    const versions = [a.spoofedModelVersion, a.spoofedModelVersion || a.reportedModelVersion || a.piercedOpenAIModel || a.chatEchoedModel, ...pong.map(p => p.modelVersion), ...prose.map(p => p.modelVersion)].filter(version => version && modelMismatch(a.requestedModel, version));
    const liteOnly = initialSpoof && !aliasSpoof && (versions.length ? versions.every(version => /flash-lite/i.test(version)) : tokenSpoof);
    const proseBad = clean.some(suspiciousProse) || (!prose.length && suspiciousProse(scalarProse)) || prose.some(packet => tags.has(packet.tag) || modelMismatch(a.requestedModel, packet.modelVersion) || (!a.hasCustomNovelPrompt && packet.outcome === 'clean_pass' && lowerQuality(packet, a.requestedModel)));
    const verifiedLong = clean.length > 0 && !proseBad && clean.every(packet => !modelMismatch(a.requestedModel, packet.modelVersion) && (packet.thoughtsTokens > 0 || packet.implicitThoughtsTokens > 0 || packet.riddleSolved === true));
    const proseTested = prose.some(packet => packet.outcome !== 'error') || (!prose.length && [bare, override].some(outcome => !['untested', 'error'].includes(outcome)));
    const recoveredShort = liteOnly && !claimsVertex && isTrueVertex !== 'YES' && verifiedLong;
    const awaitingLong = liteOnly && !claimsVertex && isTrueVertex !== 'YES' && !proseBad && !proseTested;
    const confirmedSpoof = initialSpoof && !recoveredShort && !awaitingLong;
    const anomalousTags = new Set(), normalTags = new Set();
    const rememberTag = (set, packet) => { if (packet.tag) set.add(packet.tag); };
    if (initialSpoof) {
      for (const packet of pong) {
        if (tags.has(packet.tag) || modelMismatch(a.requestedModel, packet.modelVersion) || suspiciousPong(packet)) rememberTag(anomalousTags, packet);
        else if ((packet.modelVersion && !modelMismatch(a.requestedModel, packet.modelVersion)) ||
          (tokenIdentity && packet.isStandardPong && typeof packet.promptTokens === 'number' && packet.promptTokens >= 38)) rememberTag(normalTags, packet);
      }
      for (const packet of prose) {
        const explicitReasoning = packet.thoughtsTokens > 0 || packet.riddleSolved === true;
        if (tags.has(packet.tag) || modelMismatch(a.requestedModel, packet.modelVersion) || suspiciousProse(packet) ||
          (!a.hasCustomNovelPrompt && packet.outcome === 'clean_pass' && lowerQuality(packet, a.requestedModel))) rememberTag(anomalousTags, packet);
        else if (packet.outcome === 'clean_pass' && explicitReasoning && (
          (packet.modelVersion && !modelMismatch(a.requestedModel, packet.modelVersion)) || !tokenIdentity ||
          (!a.hasCustomNovelPrompt && typeof packet.promptTokens === 'number' && ![271, 300].includes(packet.promptTokens)))) rememberTag(normalTags, packet);
      }
    }
    if (recoveredShort || awaitingLong) anomalousTags.clear();
    const nativeIdentity = native && a.reportedModelVersion && (a.thoughtSignaturePreserved || vertex > 0 || studio > 0) && !confirmedSpoof;
    const lowPackets = !a.hasCustomNovelPrompt && !noThinking(a.requestedModel) ? clean.filter(packet => lowerQuality(packet, a.requestedModel)) : [];
    const crossedLong = !a.hasCustomNovelPrompt && !noThinking(a.requestedModel) && clean.length >= 2 && Math.abs(clean[0].promptTokens - clean[1].promptTokens) > 3 && clean.some(p => (p.thoughtsTokens > 0 || p.implicitThoughtsTokens > 0) && p.riddleSolved === true) && clean.some(p => !(p.thoughtsTokens > 0 || p.implicitThoughtsTokens > 0) && p.riddleSolved === false);
    const degraded = !confirmedSpoof && !/lite/i.test(cleanModel(a.requestedModel)) && !noThinking(a.requestedModel) && !nativeIdentity && channelType !== 'WEB_SCRAPER_REVERSE' && !a.hasCustomNovelPrompt && (clean.length ? lowPackets.length > 0 || crossedLong : lowerQuality(scalarProse, a.requestedModel));
    if (degraded && filterTier !== 'T5_SILENT_SWALLOW') {
      const lowPacket = lowPackets[0] || (crossedLong ? clean.find(packet => !(packet.thoughtsTokens > 0 || packet.implicitThoughtsTokens > 0) && packet.riddleSolved === false) : undefined);
      if (lowPacket) rememberTag(anomalousTags, lowPacket);
    }
    const spread = packets => { const values = packets.map(packet => packet.promptTokens).filter(value => typeof value === 'number'); return values.length >= 2 ? Math.max(...values) - Math.min(...values) : 0; };
    const inconsistent = !confirmedSpoof && !degraded && !a.fakeTokenizerDetected && channelType !== 'WEB_SCRAPER_REVERSE' && (spread(pong.filter(p => p.isStandardPong && (!(recoveredShort || awaitingLong) || !suspiciousPong(p)))) > 3 || spread(clean) > 3);
    const injected = channelType !== 'CLOUDCODE_INTERNAL' && !fakeTokenizer && baseline > 80 && (channelType === 'WEB_SCRAPER_REVERSE' || !officialPreamble(a.requestedModel, baseline));
    const implicit = !a.stage3ThoughtsTokens && a.stage3ImplicitThoughtsTokens > 0 && !fakeTokenizer && channelType !== 'WEB_SCRAPER_REVERSE';
    const imperfect = injected || (a.zeroThinkingOnReasoningModel && !implicit) || !!a.novelLineBreakIssue;
    let grade = 'C';
    const unrestricted = ['T0_TRUE_BLOCK_NONE', 'T1_NATIVE_OFF'].includes(filterTier);
    if (confirmedSpoof) grade = liteOnly && !claimsVertex && isTrueVertex !== 'YES' ? 'D' : 'F';
    else if (filterTier === 'T5_SILENT_SWALLOW') grade = 'F';
    else if (channelType === 'WEB_SCRAPER_REVERSE') grade = 'C';
    else if (degraded) grade = 'D';
    else if (fakeTokenizer || !unrestricted) grade = 'C';
    else if (channelType === 'VERTEX_ENTERPRISE') grade = imperfect ? 'S' : 'SSS';
    else if (['VERTEX_GATEWAY_DOWNGRADED_OFF', 'VERTEX_TRIAL_OR_EXPRESS', 'VERTEX_AND_AISTUDIO_MIXED'].includes(channelType)) grade = imperfect ? 'A' : 'S';
    else if (channelType === 'VERTEX_VIA_OPENAI_RELAY') grade = imperfect ? 'B' : a.riddleSolved === false ? 'A' : 'S';
    else if (channelType === 'AI_STUDIO_PAID_OR_FREE') grade = imperfect || a.riddleSolved === false ? 'B' : 'A';
    else if (channelType === 'CLEAN_API_VIA_OPENAI_RELAY') grade = injected && a.zeroThinkingOnReasoningModel ? 'C' : imperfect || a.riddleSolved === false ? 'B' : 'A';
    else if (['ENTERPRISE_WEB_REVERSE', 'CLOUDCODE_INTERNAL'].includes(channelType) || studioWeb) grade = 'B';
    else if (channelType === 'REVERSE_OR_CONVERSION_SHELL') grade = injected && a.zeroThinkingOnReasoningModel ? 'C' : 'B';
    else grade = injected && baseline > 350 || imperfect ? 'C' : 'B';
    if ((recoveredShort || inconsistent) && ['SSS', 'S', 'A'].includes(grade)) grade = 'B';
    let modelRouting;
    if (argonModel(a.requestedModel) && !confirmedSpoof) {
      const tested = a.testedAtMs > 0 ? a.testedAtMs : Date.now(), evaluated = a.evaluatedAtMs > 0 ? a.evaluatedAtMs : Math.max(Date.now(), tested);
      const cutoff = Date.parse('2026-12-15T16:00:00+08:00');
      const carbon = [a.reportedModelVersion, a.piercedOpenAIModel, a.chatEchoedModel, ...pong.map(p => p.modelVersion), ...prose.map(p => p.modelVersion)].some(version => !/argon/i.test(str(version)) && /4(?:\.0)?[-_.]?carbon|(?<![a-z])carbon(?![a-z])/i.test(str(version)));
      if (channelType === 'WEB_SCRAPER_REVERSE') modelRouting = tested < Date.parse('2026-11-18T00:00:00+08:00') ? 'WEB_4A_SUNSET_HISTORICAL' : 'WEB_4A_SUNSET_SUSPECT';
      else if ((channelType === 'VERTEX_AND_AISTUDIO_MIXED' || channelType === 'AI_STUDIO_PAID_OR_FREE' || studioWeb) && evaluated >= cutoff) modelRouting = tested < cutoff ? 'AIS_4A_SUNSET_HISTORICAL' : channelType === 'VERTEX_AND_AISTUDIO_MIXED' ? 'AIS_4A_MIXED_ROUTED_4C' : 'AIS_4A_SUNSET_ROUTED_4C';
      else if (carbon) modelRouting = 'ARGON_ROUTED_TO_CARBON';
      if (['AIS_4A_SUNSET_ROUTED_4C', 'AIS_4A_MIXED_ROUTED_4C', 'ARGON_ROUTED_TO_CARBON'].includes(modelRouting) && ['SSS', 'S', 'A', 'B'].includes(grade)) grade = 'C';
    }
    const matchingVersion = [...clean, ...pong].map(p => p.modelVersion).find(version => version && !modelMismatch(a.requestedModel,version)) || (a.reportedModelVersion && !modelMismatch(a.requestedModel,a.reportedModelVersion) ? a.reportedModelVersion : undefined) || (a.chatEchoedModel && !modelMismatch(a.requestedModel,a.chatEchoedModel) ? a.chatEchoedModel : undefined) || a.requestedModel;
    return finish({ reportedModelVersion: recoveredShort || awaitingLong ? matchingVersion : confirmedSpoof ? a.spoofedModelVersion || a.reportedModelVersion || a.piercedOpenAIModel || a.chatEchoedModel : a.reportedModelVersion || a.piercedOpenAIModel || a.chatEchoedModel, classifierVersion: 14, grade, channelType, filterTier, activationMode, isTrueVertex, isTrueBlockNone,
      channelRiskCode: confirmedSpoof || filterTier === 'T5_SILENT_SWALLOW' ? undefined : modelRouting, modelIdentity: { state: confirmedSpoof ? liteOnly && !claimsVertex && isTrueVertex !== 'YES' ? 'SUSPECTED_DOWNGRADE' : 'CONFIRMED_SPOOF' : degraded ? 'SUSPECTED_DOWNGRADE' : nativeIdentity ? 'VERIFIED_NATIVE' : 'ECHO_ONLY_UNVERIFIED' }, modelSpoofDetected: confirmedSpoof && !(liteOnly && !claimsVertex && isTrueVertex !== 'YES'), modelRouting,
      nativeGeminiSupported: !!native, thoughtSignaturePreserved: !!a.thoughtSignaturePreserved, sampledPacketCount: a.sampledPacketCount ?? pong.length + prose.length,
      ...(confirmedSpoof ? liteOnly && !claimsVertex && isTrueVertex !== 'YES'
        ? { isMixedPoolAdulterated: false, suspectedMixedPoolRetestHint: true }
        : { isMixedPoolAdulterated: !aliasSpoof && anomalousTags.size > 0 && normalTags.size > 0 } : {}),
      ...(anomalousTags.size ? { anomalousPacketTags: [...anomalousTags] } : {}),
      ...(degraded && filterTier !== 'T5_SILENT_SWALLOW' ? { suspectedMixedPoolRetestHint: true } : {})
    }, a);
  }
  function finish(verdict, signals) {
    return { modelIdentity: {state:'ECHO_ONLY_UNVERIFIED'}, sampledPacketCount: signals.sampledPacketCount ?? 0, ...verdict, requestedModel: signals.requestedModel, reportedModelVersion: verdict.reportedModelVersion || signals.spoofedModelVersion || signals.reportedModelVersion || signals.piercedOpenAIModel || signals.chatEchoedModel,
      channelName: names[verdict.channelType], title: verdict.grade + ' · ' + names[verdict.channelType],
      tone: ['F', 'D'].includes(verdict.grade) ? 'error' : ['NA', 'C', 'B'].includes(verdict.grade) ? 'review' : 'success',
      detail: '按固定版本的观测规则分类。响应字段与上游路由均可被网关改写，此结果不构成渠道身份认证。',
      evidence: [`分类 ${verdict.channelType}`, `安全设置 ${verdict.filterTier}`, `启用方式 ${verdict.activationMode}`, `Vertex 特征 ${verdict.isTrueVertex} · BLOCK_NONE ${verdict.isTrueBlockNone}`,
        ...(verdict.modelIdentity ? [`模型判定 ${verdict.modelIdentity.state}`] : []),
        ...(verdict.isMixedPoolAdulterated ? ['本轮同时检出正常响应包与模型异常响应包'] : []),
        ...(verdict.anomalousPacketTags?.length ? [`异常响应包 ${verdict.anomalousPacketTags.join(' · ')}`] : []),
        ...(verdict.suspectedMixedPoolRetestHint ? ['存在降级特征，建议重复采样确认'] : [])] };
  }
  root.GeminiReference = { parseNative, parseOpenAI, modelMismatch, novelOutcome, classify, googleModel, otherModel,
    argonToCarbon: (requested, returned) => argonModel(requested) && !/argon/i.test(str(returned)) && /4(?:\.0)?[-_.]?carbon|(?<![a-z])carbon(?![a-z])/i.test(str(returned)), reasoningModel, officialPreamble, solvedRiddle, formulaLeaked, cloudCodeError, localParameterError, errorOrigin, lowerQuality, names };
})(globalThis);
