// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package model

import (
	"bytes"
	"encoding/json"
	"io"
	"testing"
)

var sink []byte
var errSink error

func BenchmarkWebSocketEvent_Serialization(b *testing.B) {
	b.Run("BasicEvent", func(b *testing.B) {
		event := NewWebSocketEvent(WebsocketEventPosted, "team1", "channel1", "user1", nil, "")
		event.Add("post_id", NewId())
		event.Add("user_id", NewId())
		event.Add("channel_id", NewId())
		event.Add("team_id", NewId())

		b.ResetTimer()
		for range b.N {
			sink, errSink = event.ToJSON()
		}
	})

	b.Run("LargeEvent", func(b *testing.B) {
		event := NewWebSocketEvent(WebsocketEventPosted, "team1", "channel1", "user1", nil, "")
		for i := 0; i < 50; i++ {
			event.Add("key_"+NewId(), NewId())
		}

		b.ResetTimer()
		for range b.N {
			sink, errSink = event.ToJSON()
		}
	})

	b.Run("PrecomputedEvent", func(b *testing.B) {
		event := NewWebSocketEvent(WebsocketEventPosted, "team1", "channel1", "user1", nil, "")
		event.Add("post_id", NewId())
		event.Add("user_id", NewId())
		precomputed := event.PrecomputeJSON()

		b.ResetTimer()
		for range b.N {
			sink, errSink = precomputed.ToJSON()
		}
	})
}

func BenchmarkWebSocketEvent_Deserialization(b *testing.B) {
	validEvents := [][]byte{
		[]byte(`{"event":"posted","data":{"post_id":"abc123","user_id":"user1"},"seq":1,"broadcast":{"channel_id":"chan1"}}`),
		[]byte(`{"event":"typing","data":{"key":"val"},"seq":45,"broadcast":{"user_id":"userid"}}`),
		[]byte(`{"event":"status_change","data":{"status":"online"},"seq":10,"broadcast":{}}`),
	}

	b.Run("ValidEvent", func(b *testing.B) {
		eventData := validEvents[0]
		b.ResetTimer()
		for range b.N {
			_, errSink = WebSocketEventFromJSON(bytes.NewReader(eventData))
		}
	})

	b.Run("RoundTrip", func(b *testing.B) {
		event := NewWebSocketEvent(WebsocketEventPosted, "team1", "channel1", "user1", nil, "")
		event.Add("post_id", NewId())
		eventData, _ := event.ToJSON()

		b.ResetTimer()
		for range b.N {
			ev, _ := WebSocketEventFromJSON(bytes.NewReader(eventData))
			if ev != nil {
				sink, _ = ev.ToJSON()
			}
		}
	})
}

func BenchmarkPost_Serialization(b *testing.B) {
	b.Run("BasicPost", func(b *testing.B) {
		post := &Post{
			Id:        NewId(),
			CreateAt:  1234567890,
			UpdateAt:  1234567890,
			UserId:    NewId(),
			ChannelId: NewId(),
			Message:   "Hello World",
			Props:     StringInterface{},
		}

		b.ResetTimer()
		for range b.N {
			_, errSink = post.ToJSON()
		}
	})

	b.Run("PostWithProps", func(b *testing.B) {
		post := &Post{
			Id:        NewId(),
			CreateAt:  1234567890,
			UpdateAt:  1234567890,
			UserId:    NewId(),
			ChannelId: NewId(),
			Message:   "Hello World",
			Props: StringInterface{
				"attachments": []map[string]any{
					{
						"text":  "Attachment text",
						"title": "Attachment title",
					},
				},
				"from_webhook": true,
				"override_username": "Bot",
			},
		}

		b.ResetTimer()
		for range b.N {
			_, errSink = post.ToJSON()
		}
	})

	b.Run("LargeMessagePost", func(b *testing.B) {
		largeMessage := bytes.Repeat([]byte("This is a test message. "), 100)
		post := &Post{
			Id:        NewId(),
			CreateAt:  1234567890,
			UpdateAt:  1234567890,
			UserId:    NewId(),
			ChannelId: NewId(),
			Message:   string(largeMessage),
		}

		b.ResetTimer()
		for range b.N {
			_, errSink = post.ToJSON()
		}
	})
}

func BenchmarkPost_Deserialization(b *testing.B) {
	basicPost := []byte(`{
		"id": "abc123def456",
		"create_at": 1234567890,
		"update_at": 1234567890,
		"user_id": "user123",
		"channel_id": "chan456",
		"message": "Hello World",
		"type": "",
		"props": {}
	}`)

	b.Run("BasicPost", func(b *testing.B) {
		b.ResetTimer()
		for range b.N {
			post := PostFromJSON(bytes.NewReader(basicPost))
			if post != nil {
				_, _ = post.ToJSON()
			}
		}
	})
}

func BenchmarkWebSocketEvent_Encode(b *testing.B) {
	message := NewWebSocketEvent(WebsocketEventUserAdded, "", "channelID", "", nil, "")
	message.Add("user_id", "userID")
	message.Add("team_id", "teamID")

	b.Run("EncodePrecomputed", func(b *testing.B) {
		ev := message.PrecomputeJSON()
		var seq int64
		enc := json.NewEncoder(io.Discard)

		b.ResetTimer()
		for range b.N {
			ev = ev.SetSequence(seq)
			errSink = ev.Encode(enc, io.Discard)
			seq++
		}
	})

	b.Run("EncodeWithoutPrecompute", func(b *testing.B) {
		var seq int64
		enc := json.NewEncoder(io.Discard)

		b.ResetTimer()
		for range b.N {
			ev := message.SetSequence(seq)
			errSink = ev.Encode(enc, io.Discard)
			seq++
		}
	})
}

func BenchmarkPost_IsValid(b *testing.B) {
	validPost := &Post{
		Id:        NewId(),
		ChannelId: NewId(),
		UserId:    NewId(),
		Message:   "Valid message",
	}

	invalidPost := &Post{
		Id: "",
	}

	b.Run("Valid", func(b *testing.B) {
		b.ResetTimer()
		for range b.N {
			errSink = validPost.IsValid()
		}
	})

	b.Run("Invalid", func(b *testing.B) {
		b.ResetTimer()
		for range b.N {
			errSink = invalidPost.IsValid()
		}
	})
}

func BenchmarkPost_PreSave(b *testing.B) {
	b.Run("NewPost", func(b *testing.B) {
		b.ResetTimer()
		for range b.N {
			post := &Post{
				Message:   "Test message",
				UserId:    NewId(),
				ChannelId: NewId(),
			}
			post.PreSave()
		}
	})
}

func BenchmarkPostList_Serialization(b *testing.B) {
	postList := &PostList{
		Order: []string{"post1", "post2", "post3"},
		Posts: map[string]*Post{
			"post1": {
				Id:        "post1",
				CreateAt:  1,
				UserId:    "user1",
				ChannelId: "chan1",
				Message:   "Message 1",
			},
			"post2": {
				Id:        "post2",
				CreateAt:  2,
				UserId:    "user2",
				ChannelId: "chan2",
				Message:   "Message 2",
			},
			"post3": {
				Id:        "post3",
				CreateAt:  3,
				UserId:    "user3",
				ChannelId: "chan3",
				Message:   "Message 3",
			},
		},
	}

	b.Run("ToJSON", func(b *testing.B) {
		b.ResetTimer()
		for range b.N {
			_, errSink = postList.ToJSON()
		}
	})
}

func BenchmarkWebSocketEvent_Copy(b *testing.B) {
	event := NewWebSocketEvent(WebsocketEventPosted, "team1", "channel1", "user1", nil, "")
	event.Add("post_id", NewId())
	event.Add("user_id", NewId())
	event = event.PrecomputeJSON()

	b.Run("ShallowCopy", func(b *testing.B) {
		b.ResetTimer()
		for range b.N {
			_ = event.Copy()
		}
	})

	b.Run("DeepCopy", func(b *testing.B) {
		b.ResetTimer()
		for range b.N {
			_ = event.DeepCopy()
		}
	})
}

func BenchmarkWebSocketEvent_SetSequence(b *testing.B) {
	event := NewWebSocketEvent(WebsocketEventPosted, "team1", "channel1", "user1", nil, "")
	event = event.PrecomputeJSON()

	b.Run("Precomputed", func(b *testing.B) {
		b.ResetTimer()
		for i := range b.N {
			_ = event.SetSequence(int64(i))
		}
	})

	b.Run("NonPrecomputed", func(b *testing.B) {
		nonPrecomputed := NewWebSocketEvent(WebsocketEventPosted, "team1", "channel1", "user1", nil, "")
		b.ResetTimer()
		for i := range b.N {
			_ = nonPrecomputed.SetSequence(int64(i))
		}
	})
}
