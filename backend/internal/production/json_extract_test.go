package production

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestExtractJSONObjectIgnoresFencePositionAndTrailingProse(t *testing.T) {
	raw := "下面是本集分镜：\n```json\n{\"shots\":[{\"action\":\"他抬头\"}]}\n```\n以上是全部镜头，请勿修改台词。"
	got, err := ExtractJSONObject(raw)
	if err != nil || got != `{"shots":[{"action":"他抬头"}]}` {
		t.Fatalf("got %q err %v", got, err)
	}
}

func TestExtractJSONObjectRejectsRepeatedDocuments(t *testing.T) {
	raw := "```json\n{\"shots\":[{\"action\":\"甲\"}]}\n```\n\n```json\n{\"shots\":[{\"action\":\"乙\"}]}\n```"
	got, err := ExtractJSONObject(raw)
	if !errors.Is(err, ErrNoJSON) || !strings.Contains(err.Error(), "段完整 JSON") {
		t.Fatalf("got %q err %v", got, err)
	}
}

func TestExtractJSONObjectSkipsStrayBracesInProse(t *testing.T) {
	raw := "结构形如 {字段名: 值}，本次结果：\n{\"shots\":[{\"action\":\"甲\"}]}"
	got, err := ExtractJSONObject(raw)
	if err != nil || got != `{"shots":[{"action":"甲"}]}` {
		t.Fatalf("got %q err %v", got, err)
	}
}

func TestExtractJSONObjectKeepsBracesInsideStrings(t *testing.T) {
	raw := "{\"shots\":[{\"dialogue\":\"他说“}\\\"”然后走\"}]}"
	got, err := ExtractJSONObject(raw)
	if err != nil || got != raw {
		t.Fatalf("got %q err %v", got, err)
	}
}

func TestExtractJSONObjectRepairsTrailingCommas(t *testing.T) {
	raw := "{\"shots\":[{\"action\":\"甲\",},],\"cast\":[],}"
	want := `{"shots":[{"action":"甲"}],"cast":[]}`
	got, err := ExtractJSONObject(raw)
	if err != nil || got != want {
		t.Fatalf("got %q err %v", got, err)
	}
}

func TestExtractJSONObjectRepairsRawNewlineInString(t *testing.T) {
	raw := "{\"shots\":[{\"dialogue\":\"第一行\n第二行\"}]}"
	got, err := ExtractJSONObject(raw)
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		Shots []struct {
			Dialogue string `json:"dialogue"`
		} `json:"shots"`
	}
	if err := json.Unmarshal([]byte(got), &payload); err != nil || payload.Shots[0].Dialogue != "第一行\n第二行" {
		t.Fatalf("repaired dialogue = %q, %v", payload.Shots[0].Dialogue, err)
	}
}

func TestExtractJSONObjectReportsTruncation(t *testing.T) {
	_, err := ExtractJSONObject("{\"shots\":[{\"action\":\"甲\"},{\"action\":\"乙\"")
	if !errors.Is(err, ErrNoJSON) || !strings.Contains(err.Error(), "没有完整闭合") {
		t.Fatalf("err = %v", err)
	}
}

func TestExtractJSONObjectReportsDefectPosition(t *testing.T) {
	_, err := ExtractJSONObject("{\"shots\":[{\"action\":}]}")
	if !errors.Is(err, ErrNoJSON) || !strings.Contains(err.Error(), "不合法") || !strings.Contains(err.Error(), "字节") {
		t.Fatalf("err = %v", err)
	}
}

func TestExtractJSONObjectWithoutBracesIsPlainError(t *testing.T) {
	_, err := ExtractJSONObject("本集没有可用的分镜。")
	if !errors.Is(err, ErrNoJSON) || err.Error() != ErrNoJSON.Error() {
		t.Fatalf("err = %v", err)
	}
}

func TestParseScriptAcceptsTopLevelShotArray(t *testing.T) {
	shots, err := ParseScript("[{\"action\":\"他抬头\",\"dialogue\":\"走\"}]")
	if err != nil || len(shots) != 1 || shots[0].Action != "他抬头" {
		t.Fatalf("shots %+v err %v", shots, err)
	}
}

func TestParseScriptReadsFencedEpisodeDocument(t *testing.T) {
	raw := "```json\n{\"episode\":{\"synopsis\":\"本集梗概\"},\"shots\":[{\"scene\":\"超市货架区\",\"action\":\"男主举起牙膏\",\"dialogue\":\"为什么还是黄\"}],\"cast\":[]}\n```"
	shots, err := ParseScript(raw)
	if err != nil || len(shots) != 1 || shots[0].Scene != "超市货架区" || shots[0].Dialogue != "为什么还是黄" {
		t.Fatalf("shots %+v err %v", shots, err)
	}
}

// 线上实际形态：模型把强调词写成未转义的半角引号，整份镜头表因此被判为“没有可解析的 JSON”。
func TestParseScriptRepairsUnescapedQuotesInsideString(t *testing.T) {
	body := `{
  "episode": {"synopsis": "本集梗概"},
  "shots": [
    {
      "scene": "超市货架区",
      "imagePrompt": "排列的各色美白牙膏产品，冷白荧光灯照明",
      "sourceQuote": "手从琳琅满目的"美白牙膏"架上抽出一盒"
    },
    {
      "scene": "超市互动区",
      "action": "精灵现身贴脸质问",
      "looks": {"男主": "基础造型"}
    }
  ]
}`
	shots, err := ParseScript("```json\n" + body + "\n```")
	if err != nil {
		t.Fatal(err)
	}
	if len(shots) != 2 || shots[0].SourceQuote != `手从琳琅满目的"美白牙膏"架上抽出一盒` || shots[1].Action != "精灵现身贴脸质问" {
		t.Fatalf("unexpected shots: %+v", shots)
	}
}

func TestExtractJSONObjectKeepsGenuinelyBrokenInput(t *testing.T) {
	raw := "{\"shots\":[{\"action\":\"甲\"},"
	if _, err := ExtractJSONObject(raw); !errors.Is(err, ErrNoJSON) {
		t.Fatalf("err = %v", err)
	}
}
