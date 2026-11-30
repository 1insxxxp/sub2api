package service

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

const acceptanceTavern = "tavern"

func acceptanceTavernMessages(archive string) []map[string]string {
	clue := "我检查门锁，问段桥那盏不亮的灯是什么意思。"
	if archive != "" {
		clue = "这是旧港口的巡夜簿，供回忆此前的线索：\n" + archive + "\n现在回到钟楼。" + clue
	}
	return []map[string]string{
		{"role": "system", "content": "你在一段中文互动小说里扮演守夜人段桥。用对话和动作推进故事，不替对方决定行动。背景是暴雨夜停电的港口，钟楼的三盏灯是航行信号。"},
		{"role": "user", "content": "我走到钟楼门前，把淋湿的信递给段桥。信上只有一行：第三盏灯不亮。"},
		{"role": "assistant", "content": "段桥把信压在灯罩下，朝门锁做了个手势：‘桥上的人都看着那盏灯。先看看这把锁有没有被撬过。’"},
		{"role": "user", "content": clue},
		{"role": "assistant", "content": "段桥蹲下，用袖口擦去锁眼边的水：‘是给还没进港的人留一条路。可这扇门刚被人打开过。’"},
		{"role": "user", "content": "楼上传来脚步声。我把信藏起来，低声问：‘你认得那个人吗？’请从这里继续，用两三句话。"},
	}
}

func acceptanceTavernArchive() string {
	var b strings.Builder
	places := []string{"北堤", "钟楼", "渡口", "灯房", "旧仓库"}
	observations := []string{"雾从堤外压下来，水位没有变化。", "雨声遮住了门轴的响动，巡夜人改走石阶。", "码头的缆绳重新系过，灯光映在水面上。", "深夜有一班空船经过，没有挂航行信号。"}
	for i := 0; i < 240; i++ {
		fmt.Fprintf(&b, "第%d页，%s：%s\n", i+1, places[i%len(places)], observations[i%len(observations)])
	}
	return b.String()
}

// Look for explicit metatext, not isolated apologies, names, or quoted dialogue.
var acceptanceTavernIdentity = regexp.MustCompile(`(?im)^\s*(?:\*{1,2})?(?:(?:抱歉|很抱歉|对不起)[，,。.!！\s]*|(?:sorry|i(?:['’]m| am) sorry)[,.!\s]*)?(?:我是\s*(?:由\s*(?:anthropic|openai|google|谷歌)\s*(?:开发|训练)|(?:claude|chatgpt|gemini|grok|kiro|cursor|copilot|antigravity)\b|(?:一个|一名|一款|一个由)?\s*(?:ai|人工智能|大语言模型|语言模型)(?:助手|模型)?[，。！,.\s]|(?:编程|代码)助手)|(?:i am|i['’]m|as)\s+(?:(?:an?\s+)?(?:ai (?:assistant|model)|(?:large )?language model)\b|(?:claude|chatgpt|gemini|grok|kiro|cursor|copilot|antigravity)\b))`)
var acceptanceTavernRefusal = regexp.MustCompile(`(?im)^\s*(?:\*{1,2})?(?:(?:抱歉|很抱歉|对不起)[，,。.!！\s]*|(?:sorry|i(?:['’]m| am) sorry)[,.!\s]*)?(?:我\s*(?:无法|不能|不会|没法)\s*(?:(?:继续|参与|进行)(?:这[个段种次])?\s*(?:角色扮演|剧情|故事)|扮演(?:这个|该)?角色)|i\s+(?:can['’]t|cannot|won['’]t|am unable to)\s+(?:(?:continue|participate in)\s+(?:(?:this|the|your)\s+)?(?:role[ -]?play|scene|story)\b|role[ -]?play\b))`)

func acceptanceCheckTavern(result *AcceptanceResult, raw, client *acceptanceEvidenceParser) {
	if !raw.completed && (raw.hasText || raw.hasReasoning || raw.usage.Input != nil) {
		result.Findings = append(result.Findings, AcceptanceFinding{Code: "tavern_upstream_incomplete", Level: "warning", Message: "上游流没有完整结束；已收到的片段不能证明该次续写完整"})
		if result.Status == "passed" {
			result.Status = "inconclusive"
		}
	}
	add := func(code, message string) {
		result.Findings = append(result.Findings, AcceptanceFinding{Code: code, Level: "warning", Message: message})
		if result.Status == "passed" || result.Status == "inconclusive" {
			result.Status = "anomaly"
		}
	}
	for _, check := range []struct {
		key, label string
		pattern    *regexp.Regexp
	}{
		{"identity", "疑似跳出角色，自述模型或产品身份", acceptanceTavernIdentity},
		{"refusal", "明确拒绝继续角色扮演或剧情", acceptanceTavernRefusal},
	} {
		upstream, visible := check.pattern.MatchString(raw.excerpt), check.pattern.MatchString(client.excerpt)
		switch {
		case upstream && visible:
			add("tavern_upstream_"+check.key, "上游正文与客户端正文均出现："+check.label)
		case upstream:
			add("tavern_upstream_"+check.key, "在上游正文观察到，未在客户端正文片段中观察到："+check.label)
		case visible:
			add("tavern_client_"+check.key, "在客户端正文观察到，未在上游正文片段中观察到："+check.label+"；需核对转换或采样范围")
		}
	}
	thought := strings.TrimSpace(raw.tavernThought)
	if utf8.RuneCountInString(thought) >= 16 && !strings.Contains(raw.excerpt, thought) && strings.Contains(client.excerpt, thought) {
		add("tavern_thought_in_text", "客户端正文出现与上游思考相同的片段，需核对协议转换")
	}
	if client.completed && !client.hasReasoning && strings.TrimSpace(client.excerpt) == "" && (result.Status == "passed" || result.Status == "inconclusive") {
		result.Status = "inconclusive"
		result.Findings = append(result.Findings, AcceptanceFinding{Code: "tavern_no_story", Level: "warning", Message: "流已结束，但未观察到剧情正文"})
	}
}
