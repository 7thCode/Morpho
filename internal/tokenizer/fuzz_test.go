package tokenizer

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// FuzzSegment は任意の入力で Segment がパニックせず、
// 有効な UTF-8 なら分割結果を連結すると元の文字列に戻ることを検証する。
func FuzzSegment(f *testing.F) {
	for _, seed := range []string{"", "東京都の天気", "ABC123", "らーめんを食べる", "１９８９年［注］", "a b\n。"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, text string) {
		tokens := Segment(text)
		if !utf8.ValidString(text) {
			return
		}

		var sb strings.Builder
		next := 0
		for _, tok := range tokens {
			if tok.StartPos != next || tok.EndPos <= tok.StartPos {
				t.Fatalf("不正な位置: %+v (期待する開始位置 %d)", tok, next)
			}
			next = tok.EndPos
			sb.WriteString(tok.Surface)
		}
		if sb.String() != text {
			t.Fatalf("連結結果が入力と異なる: got %q, want %q", sb.String(), text)
		}
	})
}
