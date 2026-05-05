// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

//go:build fuzz_regression
// +build fuzz_regression

package model

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// FuzzVulnerableExample 是一个故意包含潜在漏洞的示例函数，用于测试 Fuzz 测试门禁。
// 此函数在处理某些输入时会导致 panic，用于验证 Fuzz 测试能够发现问题。
//
// 注意：此文件仅用于演示 Fuzz 测试门禁功能，不应合并到生产代码中。
// 使用 `go test -tags=fuzz_regression` 来运行这些测试。

func vulnerableJSONParse(data []byte) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	if val, ok := result["crash_me"]; ok {
		if strVal, ok := val.(string); ok {
			if len(strVal) > 0 && strVal[0] == '!' {
				panic("intentional crash for fuzz testing")
			}
		}
	}

	if val, ok := result["nested"]; ok {
		nested, ok := val.(map[string]interface{})
		if ok {
			_ = nested["key"]
		}
	}

	return result, nil
}

func FuzzVulnerableExample(f *testing.F) {
	seedCorpus := [][]byte{
		[]byte(`{"test": "value"}`),
		[]byte(`{"crash_me": "safe"}`),
		[]byte(`{"nested": {}}`),
		[]byte(`{"key": "value"}`),
	}

	for _, seed := range seedCorpus {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("panic detected: %v", r)
			}
		}()

		_, _ = vulnerableJSONParse(data)
	})
}

func BenchmarkVulnerableExample_Baseline(b *testing.B) {
	testData := []byte(`{"test": "value", "nested": {"key": "value"}}`)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = vulnerableJSONParse(testData)
	}
}

func BenchmarkVulnerableExample_Slow(b *testing.B) {
	testData := []byte(`{"test": "value", "nested": {"key": "value"}}`)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for j := 0; j < 100; j++ {
			_ = strings.Repeat("x", 100)
		}
		_, _ = vulnerableJSONParse(testData)
	}
}

func BenchmarkVulnerableExample_VerySlow(b *testing.B) {
	testData := []byte(`{"test": "value", "nested": {"key": "value"}}`)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		time.Sleep(1 * time.Millisecond)
		_, _ = vulnerableJSONParse(testData)
	}
}
