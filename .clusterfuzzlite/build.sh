#!/bin/bash -eu

# Go のネイティブ fuzz テスト(func FuzzXxx)を ClusterFuzzLite 用にビルドする。
# compile_native_go_fuzzer <パッケージのパス> <fuzz 関数名> <fuzzer 名>
go get github.com/AdamKorcz/go-118-fuzz-build/testing

compile_native_go_fuzzer github.com/7thCode/morpho FuzzAnalyze fuzz_analyze
compile_native_go_fuzzer github.com/7thCode/morpho FuzzTrain fuzz_train
compile_native_go_fuzzer github.com/7thCode/morpho/internal/tokenizer FuzzSegment fuzz_segment
compile_native_go_fuzzer github.com/7thCode/morpho/internal/dictionary FuzzLoad fuzz_load
