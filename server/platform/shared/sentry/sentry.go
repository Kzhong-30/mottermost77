// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sentry

import (
	"context"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/getsentry/sentry-go"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/shared/mlog"
)

const (
	EnvSentryDSN         = "MM_SENTRY_DSN"
	EnvSentryEnvironment = "MM_SENTRY_ENVIRONMENT"
	EnvSentryRelease     = "MM_SENTRY_RELEASE"
	EnvSentryDebug       = "MM_SENTRY_DEBUG"
	EnvSentrySampleRate  = "MM_SENTRY_SAMPLE_RATE"
	EnvSentryTracesRate  = "MM_SENTRY_TRACES_RATE"
	EnvSentryTagsPrefix  = "MM_SENTRY_TAG_"
)

var (
	initialized bool
	clientOpts  sentry.ClientOptions
)

type Config struct {
	DSN              string
	Environment      string
	Release          string
	Debug            bool
	SampleRate       float64
	TracesSampleRate float64
	Tags             map[string]string
	AttachStacktrace bool
}

func DefaultConfig() *Config {
	return &Config{
		DSN:              "",
		Environment:      "production",
		Release:          model.BuildHash,
		Debug:            false,
		SampleRate:       1.0,
		TracesSampleRate: 0.0,
		Tags:             make(map[string]string),
		AttachStacktrace: true,
	}
}

func ConfigFromEnv() *Config {
	cfg := DefaultConfig()

	if dsn := os.Getenv(EnvSentryDSN); dsn != "" {
		cfg.DSN = dsn
	}

	if env := os.Getenv(EnvSentryEnvironment); env != "" {
		cfg.Environment = env
	}

	if release := os.Getenv(EnvSentryRelease); release != "" {
		cfg.Release = release
	}

	if debug := os.Getenv(EnvSentryDebug); debug != "" {
		cfg.Debug, _ = strconv.ParseBool(debug)
	}

	if sampleRate := os.Getenv(EnvSentrySampleRate); sampleRate != "" {
		if rate, err := strconv.ParseFloat(sampleRate, 64); err == nil {
			cfg.SampleRate = rate
		}
	}

	if tracesRate := os.Getenv(EnvSentryTracesRate); tracesRate != "" {
		if rate, err := strconv.ParseFloat(tracesRate, 64); err == nil {
			cfg.TracesSampleRate = rate
		}
	}

	for _, envVar := range os.Environ() {
		parts := strings.SplitN(envVar, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key, value := parts[0], parts[1]
		if strings.HasPrefix(key, EnvSentryTagsPrefix) {
			tagKey := strings.TrimPrefix(key, EnvSentryTagsPrefix)
			tagKey = strings.ToLower(strings.ReplaceAll(tagKey, "_", "."))
			cfg.Tags[tagKey] = value
		}
	}

	return cfg
}

func Init(cfg *Config) error {
	if initialized {
		return nil
	}

	if cfg == nil {
		cfg = DefaultConfig()
	}

	if cfg.DSN == "" {
		mlog.Warn("Sentry DSN not provided, skipping initialization")
		return nil
	}

	clientOpts = sentry.ClientOptions{
		Dsn:              cfg.DSN,
		Environment:      cfg.Environment,
		Release:          cfg.Release,
		Debug:            cfg.Debug,
		SampleRate:       cfg.SampleRate,
		TracesSampleRate: cfg.TracesSampleRate,
		AttachStacktrace: cfg.AttachStacktrace,
		BeforeSend: func(event *sentry.Event, hint *sentry.EventHint) *sentry.Event {
			return sanitizeEvent(event)
		},
	}

	if err := sentry.Init(clientOpts); err != nil {
		mlog.Warn("Sentry initialization failed", mlog.Err(err))
		return err
	}

	for key, value := range cfg.Tags {
		sentry.ConfigureScope(func(scope *sentry.Scope) {
			scope.SetTag(key, value)
		})
	}

	initialized = true
	mlog.Info("Sentry initialized successfully",
		mlog.String("environment", cfg.Environment),
		mlog.String("release", cfg.Release),
	)

	return nil
}

func IsInitialized() bool {
	return initialized
}

func Close(timeout time.Duration) {
	if initialized {
		sentry.Flush(timeout)
		initialized = false
	}
}

func sanitizeEvent(event *sentry.Event) *sentry.Event {
	if event.Request != nil {
		event.Request.Cookies = ""
		event.Request.QueryString = ""
		event.Request.Headers = nil
		event.Request.Data = ""
		event.Request.Env = nil
	}

	for i := range event.Exception {
		event.Exception[i].Value = sanitizeString(event.Exception[i].Value)
	}

	for key := range event.Extra {
		if strings.Contains(strings.ToLower(key), "token") ||
			strings.Contains(strings.ToLower(key), "password") ||
			strings.Contains(strings.ToLower(key), "secret") ||
			strings.Contains(strings.ToLower(key), "api_key") ||
			strings.Contains(strings.ToLower(key), "apikey") {
			event.Extra[key] = "[REDACTED]"
		}
	}

	return event
}

func sanitizeString(s string) string {
	sensitivePatterns := []string{
		"token",
		"password",
		"secret",
		"api_key",
		"apikey",
		"authorization",
		"bearer",
	}

	lower := strings.ToLower(s)
	for _, pattern := range sensitivePatterns {
		if strings.Contains(lower, pattern) {
			return "[REDACTED - may contain sensitive data]"
		}
	}

	return s
}

func CaptureError(err error, tags ...map[string]string) *sentry.EventID {
	if !initialized || err == nil {
		return nil
	}

	localHub := sentry.CurrentHub().Clone()
	localHub.ConfigureScope(func(scope *sentry.Scope) {
		for _, tagMap := range tags {
			for key, value := range tagMap {
				scope.SetTag(key, value)
			}
		}
	})

	return localHub.CaptureException(err)
}

func CaptureMessage(msg string, tags ...map[string]string) *sentry.EventID {
	if !initialized || msg == "" {
		return nil
	}

	localHub := sentry.CurrentHub().Clone()
	localHub.ConfigureScope(func(scope *sentry.Scope) {
		for _, tagMap := range tags {
			for key, value := range tagMap {
				scope.SetTag(key, value)
			}
		}
	})

	return localHub.CaptureMessage(msg)
}

func CapturePanic(fn func()) {
	if !initialized {
		fn()
		return
	}

	defer func() {
		if r := recover(); r != nil {
			err, ok := r.(error)
			if !ok {
				err = nil
			}

			eventID := sentry.CurrentHub().RecoverWithContext(
				context.Background(),
				r,
			)

			if eventID != nil {
				mlog.Error("Panic captured and sent to Sentry",
					mlog.String("event_id", string(*eventID)),
					mlog.String("stack", string(debug.Stack())),
				)
			}

			if err != nil {
				panic(r)
			}
			panic(r)
		}
	}()

	fn()
}

func WithScope(scopeFunc func(scope *sentry.Scope)) {
	if !initialized {
		return
	}
	sentry.ConfigureScope(scopeFunc)
}

func StartTransaction(ctx context.Context, name string, operation string) *sentry.Span {
	if !initialized {
		return nil
	}
	return sentry.StartSpan(ctx, operation, sentry.TransactionName(name))
}

func SetTag(key, value string) {
	if !initialized {
		return
	}
	sentry.ConfigureScope(func(scope *sentry.Scope) {
		scope.SetTag(key, value)
	})
}

func SetUser(user *sentry.User) {
	if !initialized {
		return
	}
	sentry.ConfigureScope(func(scope *sentry.Scope) {
		scope.SetUser(*user)
	})
}

func SetContext(key string, value map[string]interface{}) {
	if !initialized {
		return
	}
	sentry.ConfigureScope(func(scope *sentry.Scope) {
		scope.SetContext(key, value)
	})
}

func AddBreadcrumb(breadcrumb *sentry.Breadcrumb) {
	if !initialized {
		return
	}
	sentry.AddBreadcrumb(breadcrumb)
}

func Flush(timeout time.Duration) bool {
	if !initialized {
		return true
	}
	return sentry.Flush(timeout)
}
