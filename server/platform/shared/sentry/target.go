// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sentry

import (
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/mattermost/logr/v2"

	"github.com/mattermost/mattermost/server/public/shared/mlog"
)

type SentryTarget struct {
	minLevel logr.Level
}

func NewSentryTarget(minLevel logr.Level) *SentryTarget {
	return &SentryTarget{
		minLevel: minLevel,
	}
}

func (st *SentryTarget) Init(info logr.TargetInfo) error {
	return nil
}

func (st *SentryTarget) Shutdown() error {
	Flush(2 * time.Second)
	return nil
}

func (st *SentryTarget) IsLevelEnabled(level logr.Level) bool {
	if !IsInitialized() {
		return false
	}
	return level.ID <= st.minLevel.ID
}

func (st *SentryTarget) Write(rec logr.LogRec) error {
	if !IsInitialized() {
		return nil
	}

	var err error
	var errMsg string

	tags := make(map[string]string)
	extra := make(map[string]interface{})

	level := rec.Level()
	fields := rec.Fields()
	msg := rec.Message()

	for _, field := range fields {
		switch field.Key {
		case "error":
			if e, ok := field.Interface.(error); ok {
				err = e
			} else {
				errMsg = field.String
			}
		case "caller":
			tags["caller"] = field.String
		default:
			extra[field.Key] = fieldValueToInterface(field)
		}
	}

	sentryLevel := logrLevelToSentryLevel(level)

	localHub := sentry.CurrentHub().Clone()
	localHub.ConfigureScope(func(scope *sentry.Scope) {
		scope.SetLevel(sentryLevel)
		for key, value := range tags {
			scope.SetTag(key, value)
		}
		for key, value := range extra {
			scope.SetExtra(key, value)
		}
	})

	if err != nil {
		localHub.CaptureException(err)
	} else if errMsg != "" {
		localHub.CaptureMessage(errMsg)
	} else {
		localHub.CaptureMessage(msg)
	}

	return nil
}

func fieldValueToInterface(field logr.Field) interface{} {
	switch field.Type {
	case logr.StringType:
		return field.String
	case logr.BoolType:
		return field.Integer == 1
	case logr.Int8Type, logr.Int16Type, logr.Int32Type, logr.Int64Type, logr.IntType:
		return field.Integer
	case logr.Uint8Type, logr.Uint16Type, logr.Uint32Type, logr.Uint64Type, logr.UintptrType:
		return field.Integer
	case logr.Float32Type, logr.Float64Type:
		return field.Float
	case logr.InterfaceType:
		return field.Interface
	case logr.ArrayType:
		return field.Interface
	case logr.MapType:
		return field.Interface
	default:
		return field.String
	}
}

func logrLevelToSentryLevel(level logr.Level) sentry.Level {
	switch level.ID {
	case mlog.LvlPanic.ID, mlog.LvlFatal.ID, mlog.LvlCritical.ID:
		return sentry.LevelFatal
	case mlog.LvlError.ID:
		return sentry.LevelError
	case mlog.LvlWarn.ID:
		return sentry.LevelWarning
	case mlog.LvlInfo.ID:
		return sentry.LevelInfo
	case mlog.LvlDebug.ID, mlog.LvlTrace.ID:
		return sentry.LevelDebug
	default:
		return sentry.LevelError
	}
}

func GetSentryTargetFactory() mlog.TargetFactory {
	return func(options map[string]any) (mlog.Target, error) {
		minLevel := mlog.LvlError

		if levelVal, ok := options["min_level"]; ok {
			if levelStr, ok := levelVal.(string); ok {
				switch levelStr {
				case "warn", "warning":
					minLevel = mlog.LvlWarn
				case "error":
					minLevel = mlog.LvlError
				case "critical", "fatal", "panic":
					minLevel = mlog.LvlCritical
				}
			}
		}

		return NewSentryTarget(minLevel), nil
	}
}
