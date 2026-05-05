// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

//go:build bench_e2e
// +build bench_e2e

package app

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/shared/i18n"
	"github.com/mattermost/mattermost/server/v8/channels/app/platform"
)

type messageLatencyResult struct {
	createPostLatency    time.Duration
	broadcastLatency     time.Duration
	totalLatency         time.Duration
	messageReceivedCount int64
}

func BenchmarkMessageSendLatency_SingleUser(b *testing.B) {
	th := Setup(b).InitBasic(b)
	defer th.TearDown()

	session, err := th.App.CreateSession(th.Context, &model.Session{
		UserId: th.BasicUser.Id,
		Roles:  th.BasicUser.GetRawRoles(),
	})
	require.Nil(b, err)

	wc := &platform.WebConn{
		Platform: th.Server.Platform(),
		Suite:    th.App,
		UserId:   th.BasicUser.Id,
		T:        i18n.T,
	}
	connID := model.NewId()
	wc.SetConnectionID(connID)
	wc.SetSession(session)
	wc.SetSessionToken(session.Token)
	wc.SetSessionExpiresAt(session.ExpiresAt)

	var messageCount int64

	hookID := th.App.Srv().Platform().AddWebSocketBroadcastHook(func(event *model.WebSocketEvent, webConn *platform.WebConn) {
		if event.EventType() == model.WebsocketEventPosted && webConn.UserId == th.BasicUser.Id {
			atomic.AddInt64(&messageCount, 1)
		}
	})
	defer th.App.Srv().Platform().RemoveWebSocketBroadcastHook(hookID)

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		start := time.Now()

		post := &model.Post{
			UserId:    th.BasicUser.Id,
			ChannelId: th.BasicChannel.Id,
			Message:   "Benchmark message " + time.Now().String(),
		}

		createStart := time.Now()
		createdPost, _, appErr := th.App.CreatePost(th.Context, post, th.BasicChannel, model.CreatePostFlags{
			TriggerWebhooks: false,
			SetOnline:       false,
		})
		createLatency := time.Since(createStart)
		require.Nil(b, appErr)
		require.NotNil(b, createdPost)

		broadcastStart := time.Now()
		timeout := 500 * time.Millisecond
		deadline := time.Now().Add(timeout)
		expectedCount := int64(i + 1)

		for atomic.LoadInt64(&messageCount) < expectedCount && time.Now().Before(deadline) {
			time.Sleep(1 * time.Millisecond)
		}

		broadcastLatency := time.Since(broadcastStart)
		totalLatency := time.Since(start)

		b.ReportMetric(float64(createLatency.Nanoseconds())/1e6, "create_latency_ms")
		b.ReportMetric(float64(broadcastLatency.Nanoseconds())/1e6, "broadcast_latency_ms")
		b.ReportMetric(float64(totalLatency.Nanoseconds())/1e6, "total_latency_ms")
	}
}

func BenchmarkMessageSendLatency_MultipleUsers(b *testing.B) {
	th := Setup(b).InitBasic(b)
	defer th.TearDown()

	const numUsers = 3
	users := make([]*model.User, numUsers)
	sessions := make([]*model.Session, numUsers)
	webConns := make([]*platform.WebConn, numUsers)

	for i := 0; i < numUsers; i++ {
		users[i] = th.CreateUser(b)
		th.LinkUserToTeam(b, users[i], th.BasicTeam)
		th.AddUserToChannel(b, users[i], th.BasicChannel)

		sessions[i], _ = th.App.CreateSession(th.Context, &model.Session{
			UserId: users[i].Id,
			Roles:  users[i].GetRawRoles(),
		})

		webConns[i] = &platform.WebConn{
			Platform: th.Server.Platform(),
			Suite:    th.App,
			UserId:   users[i].Id,
			T:        i18n.T,
		}
		connID := model.NewId()
		webConns[i].SetConnectionID(connID)
		webConns[i].SetSession(sessions[i])
		webConns[i].SetSessionToken(sessions[i].Token)
		webConns[i].SetSessionExpiresAt(sessions[i].ExpiresAt)
	}

	var messageCount int64

	hookID := th.App.Srv().Platform().AddWebSocketBroadcastHook(func(event *model.WebSocketEvent, webConn *platform.WebConn) {
		if event.EventType() == model.WebsocketEventPosted {
			atomic.AddInt64(&messageCount, 1)
		}
	})
	defer th.App.Srv().Platform().RemoveWebSocketBroadcastHook(hookID)

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		start := time.Now()

		post := &model.Post{
			UserId:    th.BasicUser.Id,
			ChannelId: th.BasicChannel.Id,
			Message:   "Multi-user benchmark message",
		}

		createStart := time.Now()
		createdPost, _, appErr := th.App.CreatePost(th.Context, post, th.BasicChannel, model.CreatePostFlags{
			TriggerWebhooks: false,
			SetOnline:       false,
		})
		createLatency := time.Since(createStart)
		require.Nil(b, appErr)
		require.NotNil(b, createdPost)

		broadcastStart := time.Now()
		timeout := 500 * time.Millisecond
		deadline := time.Now().Add(timeout)
		expectedCount := int64((i + 1) * numUsers)

		for atomic.LoadInt64(&messageCount) < expectedCount && time.Now().Before(deadline) {
			time.Sleep(1 * time.Millisecond)
		}

		broadcastLatency := time.Since(broadcastStart)
		totalLatency := time.Since(start)

		b.ReportMetric(float64(createLatency.Nanoseconds())/1e6, "create_latency_ms")
		b.ReportMetric(float64(broadcastLatency.Nanoseconds())/1e6, "broadcast_latency_ms")
		b.ReportMetric(float64(totalLatency.Nanoseconds())/1e6, "total_latency_ms")
	}
}

func BenchmarkMessageSendLatency_WebSocketEventEncoding(b *testing.B) {
	th := Setup(b).InitBasic(b)
	defer th.TearDown()

	post := th.CreatePost(b)

	broadcast := &model.WebsocketBroadcast{
		ChannelId: th.BasicChannel.Id,
		TeamId:    th.BasicTeam.Id,
		OmitUsers: map[string]bool{},
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		start := time.Now()

		event := model.NewWebSocketEvent(model.WebsocketEventPosted, broadcast.TeamId, broadcast.ChannelId, "", nil, "")
		event = event.SetBroadcast(broadcast)
		event.Add("post", post.ToJSON())
		event.Add("channel_id", broadcast.ChannelId)
		event.Add("team_id", broadcast.TeamId)

		_ = event.ToJSON()

		latency := time.Since(start)
		b.ReportMetric(float64(latency.Nanoseconds())/1e6, "encode_latency_ms")
	}
}

func BenchmarkMessageSendLatency_CreatePostOnly(b *testing.B) {
	th := Setup(b).InitBasic(b)
	defer th.TearDown()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		post := &model.Post{
			UserId:    th.BasicUser.Id,
			ChannelId: th.BasicChannel.Id,
			Message:   "Benchmark message",
		}

		start := time.Now()
		createdPost, _, appErr := th.App.CreatePost(th.Context, post, th.BasicChannel, model.CreatePostFlags{
			TriggerWebhooks: false,
			SetOnline:       false,
		})
		latency := time.Since(start)

		require.Nil(b, appErr)
		require.NotNil(b, createdPost)

		b.ReportMetric(float64(latency.Nanoseconds())/1e6, "create_post_latency_ms")
	}
}

func BenchmarkMessageSendLatency_Concurrent(b *testing.B) {
	th := Setup(b).InitBasic(b)
	defer th.TearDown()

	const concurrency = 10

	b.ResetTimer()
	b.ReportAllocs()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			post := &model.Post{
				UserId:    th.BasicUser.Id,
				ChannelId: th.BasicChannel.Id,
				Message:   "Concurrent benchmark message",
			}

			start := time.Now()
			createdPost, _, appErr := th.App.CreatePost(th.Context, post, th.BasicChannel, model.CreatePostFlags{
				TriggerWebhooks: false,
				SetOnline:       false,
			})
			latency := time.Since(start)

			if appErr != nil {
				b.Errorf("CreatePost failed: %v", appErr)
			}
			if createdPost == nil {
				b.Error("createdPost is nil")
			}

			b.ReportMetric(float64(latency.Nanoseconds())/1e6, "concurrent_create_latency_ms")
		}
	})
}
