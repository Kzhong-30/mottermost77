// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

//go:build go1.18

package model

import (
	"bytes"
	"strings"
	"testing"
)

func FuzzPostFromJSON(f *testing.F) {
	validSeeds := []string{
		`{"id": "post1", "create_at": 1234567890, "update_at": 1234567890, "user_id": "user1", "channel_id": "chan1", "message": "Hello World"}`,
		`{"id": "post2", "create_at": 1234567890, "user_id": "user2", "channel_id": "chan2", "message": "Test", "props": {"key": "value"}}`,
		`{"id": "post3", "create_at": 0, "user_id": "", "channel_id": "", "message": ""}`,
	}

	for _, seed := range validSeeds {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) == 0 {
			return
		}

		post := PostFromJSON(bytes.NewReader(data))

		if post != nil {
			jsonData, err := post.ToJSON()
			if err != nil {
				t.Logf("Failed to re-serialize post: %v", err)
				return
			}

			if jsonData == "" {
				t.Logf("Re-serialization produced empty string")
			}

			post2 := PostFromJSON(strings.NewReader(jsonData))
			if post2 == nil && jsonData != "" {
				t.Logf("Failed to re-parse valid post JSON: %s", jsonData)
			}

			if post.IsValid() == nil {
				clone := post.Clone()
				if clone == nil {
					t.Errorf("Clone returned nil for valid post")
				}
			}
		}
	})
}

func FuzzPostListFromJSON(f *testing.F) {
	validSeeds := []string{
		`{"order": ["post1", "post2"], "posts": {"post1": {"id": "post1", "message": "test1"}, "post2": {"id": "post2", "message": "test2"}}}`,
		`{"order": [], "posts": {}}`,
		`{"order": ["p1"], "posts": {"p1": {"id": "p1"}}}`,
	}

	for _, seed := range validSeeds {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) == 0 {
			return
		}

		list := PostListFromJSON(bytes.NewReader(data))

		if list != nil {
			jsonData, err := list.ToJSON()
			if err != nil {
				t.Logf("Failed to re-serialize post list: %v", err)
			}

			if jsonData == "" {
				t.Logf("Re-serialization produced empty string")
			}
		}
	})
}

func FuzzPostEtag(f *testing.F) {
	f.Add("post1", int64(1234567890))
	f.Add("p2", int64(0))
	f.Add("very-long-post-id-that-might-cause-issues", int64(999999999999999))

	f.Fuzz(func(t *testing.T, postId string, updateAt int64) {
		if len(postId) > 1000 {
			return
		}

		etag := GetEtagForPosts(postId, updateAt)
		if etag == "" {
			t.Logf("GetEtagForPosts returned empty string for id=%s, updateAt=%d", postId, updateAt)
		}

		post := &Post{
			Id:       postId,
			UpdateAt: updateAt,
		}
		etag2 := post.Etag()
		if etag2 == "" {
			t.Logf("Post.Etag returned empty string for id=%s, updateAt=%d", postId, updateAt)
		}
	})
}

func FuzzPostIsValid(f *testing.F) {
	f.Add("valid1234567890abcdefghijkl", "channel1234567890abcdefghijkl", "user1234567890abcdefghijkl", "Hello World")
	f.Add("", "", "", "")
	f.Add("short", "ch", "u", "A")

	f.Fuzz(func(t *testing.T, postId, channelId, userId, message string) {
		post := &Post{
			Id:        postId,
			ChannelId: channelId,
			UserId:    userId,
			Message:   message,
		}

		err := post.IsValid()

		if err != nil {
			if err.Where == "" {
				t.Errorf("AppError missing Where field")
			}
			if err.Id == "" {
				t.Errorf("AppError missing Id field")
			}
			if err.Message == "" {
				t.Errorf("AppError missing Message field")
			}
		}
	})
}

func FuzzPostPreSave(f *testing.F) {
	f.Add("test message", "user1", "channel1")
	f.Add("", "", "")
	f.Add(strings.Repeat("a", 1000), "u", "c")

	f.Fuzz(func(t *testing.T, message, userId, channelId string) {
		if len(message) > 100000 {
			return
		}

		post := &Post{
			Message:   message,
			UserId:    userId,
			ChannelId: channelId,
		}

		post.PreSave()

		if post.CreateAt <= 0 {
			t.Logf("PreSave did not set CreateAt properly: %d", post.CreateAt)
		}

		if post.UpdateAt <= 0 {
			t.Logf("PreSave did not set UpdateAt properly: %d", post.UpdateAt)
		}

		if post.Id == "" {
			t.Logf("PreSave did not generate an Id")
		}
	})
}
