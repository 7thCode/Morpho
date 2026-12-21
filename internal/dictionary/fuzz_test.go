package dictionary

import (
	"os"
	"path/filepath"
	"testing"
)

// FuzzLoad は任意のバイト列を辞書ファイルとして読み込んでもパニックしないことを検証する。
func FuzzLoad(f *testing.F) {
	f.Add([]byte(""))
	f.Add([]byte("{}"))
	f.Add([]byte(`{"entries":{"猫":{"surface":"猫","pos":"名詞","freq":1}},"version":1}`))
	f.Add([]byte(`{"entries":null,"model":{},"counts":{}}`))
	f.Add([]byte("not json"))

	f.Fuzz(func(t *testing.T, data []byte) {
		dir, err := os.MkdirTemp("", "fuzz-dict-")
		if err != nil {
			t.Fatal(err)
		}
		defer os.RemoveAll(dir)

		path := filepath.Join(dir, "dict.json")
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		d, err := Load(path)
		if err != nil {
			return
		}
		if d == nil || d.Entries == nil {
			t.Fatalf("成功時は Entries が初期化されているべき: %+v", d)
		}
	})
}
