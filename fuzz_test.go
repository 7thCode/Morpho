package morpho

import (
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// fuzzCorpus は fuzz 用の学習済みモデルを作るための小さなコーパス。
const fuzzCorpus = "私/名詞 は/助詞 学生/名詞 です/助動詞 。/記号\n東京の天気は晴れです。\n"

func newTrainedAnalyzer() (*Analyzer, error) {
	a := NewInMemory()
	if err := a.Train(fuzzCorpus); err != nil {
		return nil, err
	}
	return a, nil
}

// withoutSpace は空白文字(改行を含む)を取り除く。Analyze は空白と改行を出力しないため。
func withoutSpace(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s)
}

// FuzzAnalyze は学習済み・未学習どちらの経路でも Analyze がパニックせず、
// 有効な UTF-8 なら形態素の表層形を連結すると(空白を除いて)元の文字列に戻ることを検証する。
func FuzzAnalyze(f *testing.F) {
	for _, seed := range []string{"", "私は学生です。", "東京の天気は晴れ！明日は？", "ABC 123\nあ", "。。。"} {
		f.Add(seed)
	}
	trained, err := newTrainedAnalyzer()
	if err != nil {
		f.Fatalf("学習に失敗: %v", err)
	}
	untrained := NewInMemory()

	f.Fuzz(func(t *testing.T, text string) {
		for name, a := range map[string]*Analyzer{"trained": trained, "untrained": untrained} {
			morphemes, err := a.Analyze(text)
			if err != nil {
				t.Fatalf("%s: Analyze が失敗: %v", name, err)
			}
			if !utf8.ValidString(text) {
				continue
			}
			var sb strings.Builder
			for _, m := range morphemes {
				if m.POS == "" {
					t.Fatalf("%s: 品詞が空: %+v", name, m)
				}
				sb.WriteString(m.Surface)
			}
			if got, want := withoutSpace(sb.String()), withoutSpace(text); got != want {
				t.Fatalf("%s: 連結結果が入力と異なる: got %q, want %q", name, got, want)
			}
		}
	})
}

// FuzzTrain は任意のコーパスで Train がパニックせず、
// 成功した後の Analyze も正常に動くことを検証する。
func FuzzTrain(f *testing.F) {
	for _, seed := range []string{fuzzCorpus, "", "/", "a/b/c d/", "私/名詞\n\n猫/未知語 /記号", "東京の天気。"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, corpus string) {
		a := NewInMemory()
		if err := a.Train(corpus); err != nil {
			return
		}
		if _, err := a.Analyze("私は学生です。東京の天気は晴れ"); err != nil {
			t.Fatalf("学習後の Analyze が失敗: %v", err)
		}
	})
}
