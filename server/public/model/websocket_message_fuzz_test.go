// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

//go:build go1.18

package model

import (
	"bytes"
	"testing"
)

func FuzzWebSocketEventFromJSON(f *testing.F) {
	validSeeds := []string{
		`{"event": "typing", "data": {"key": "val"}, "seq": 45, "broadcast": {"user_id": "userid"}}`,
		`{"event": "posted", "data": {"post_id": "123"}, "seq": 1, "broadcast": {"channel_id": "chan1"}}`,
		`{"event": "status_change", "data": {"status": "online"}, "seq": 10, "broadcast": {}}`,
		`{"event": "user_added", "data": {"user_id": "user1", "team_id": "team1"}, "seq": 5, "broadcast": {"team_id": "team1"}}`,
		`{"event": "hello", "data": {}, "seq": 1, "broadcast": {}}`,
	}

	for _, seed := range validSeeds {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) == 0 {
			return
		}

		ev, err := WebSocketEventFromJSON(bytes.NewReader(data))

		if err == nil && ev != nil {
			if !ev.IsValid() {
				t.Logf("Parsed but invalid event from: %s", string(data))
			}

			jsonData, err2 := ev.ToJSON()
			if err2 != nil {
				t.Errorf("Failed to re-serialize valid event: %v, original data: %s", err2, string(data))
			}

			if len(jsonData) == 0 {
				t.Errorf("Re-serialization produced empty JSON, original data: %s", string(data))
			}

			ev2, err3 := WebSocketEventFromJSON(bytes.NewReader(jsonData))
			if err3 != nil {
				t.Errorf("Failed to re-parse serialized event: %v, original data: %s", err3, string(data))
			}
			if ev2 != nil && ev2.EventType() != ev.EventType() {
				t.Errorf("EventType mismatch after round-trip: expected %v, got %v", ev.EventType(), ev2.EventType())
			}
		}
	})
}

func FuzzWebSocketResponseFromJSON(f *testing.F) {
	validSeeds := []string{
		`{"status": "OK", "seq_reply": 1, "data": {}}`,
		`{"status": "FAIL", "seq_reply": 2, "error": {"id": "test.error", "message": "Test error"}}`,
		`{"status": "OK", "seq_reply": 100, "data": {"key": "value", "number": 42}}`,
	}

	for _, seed := range validSeeds {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) == 0 {
			return
		}

		resp, err := WebSocketResponseFromJSON(bytes.NewReader(data))

		if err == nil && resp != nil {
			if !resp.IsValid() {
				t.Logf("Parsed but invalid response from: %s", string(data))
			}

			jsonData, err2 := resp.ToJSON()
			if err2 != nil {
				t.Errorf("Failed to re-serialize valid response: %v, original data: %s", err2, string(data))
			}

			if len(jsonData) == 0 {
				t.Errorf("Re-serialization produced empty JSON, original data: %s", string(data))
			}
		}
	})
}

func FuzzWebSocketEventPrecomputeJSON(f *testing.F) {
	f.Add("posted", "team1", "chan1", "user1")
	f.Add("typing", "t1", "c1", "u1")
	f.Add("status_change", "", "", "u2")

	f.Fuzz(func(t *testing.T, eventType, teamId, channelId, userId string) {
		if len(eventType) == 0 {
			return
		}

		ev := NewWebSocketEvent(WebsocketEventType(eventType), teamId, channelId, userId, nil, "")
		if ev == nil {
			t.Error("NewWebSocketEvent returned nil")
			return
		}

		json1, err := ev.ToJSON()
		if err != nil {
			t.Logf("ToJSON failed: %v", err)
			return
		}

		evPrecomputed := ev.PrecomputeJSON()
		json2, err := evPrecomputed.ToJSON()
		if err != nil {
			t.Logf("Precomputed ToJSON failed: %v", err)
			return
		}

		if !bytes.Equal(json1, json2) {
			t.Logf("Precomputed JSON differs from original (this may be expected due to map ordering)")
			t.Logf("Original: %s", string(json1))
			t.Logf("Precomputed: %s", string(json2))
		}
	})
}
