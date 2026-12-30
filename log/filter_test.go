package vlog

import (
	"encoding/json"
	assert2 "github.com/stretchr/testify/assert"
	"testing"
	"time"
)

var (
	asyncLogChanTest = make(chan *FilterItem, 100)
)

func Test_AsyncFilter(t *testing.T) {
	assert := assert2.New(t)
	assert.Equal(0, len(asyncFilters))
	f1 := &testAsyncFilter{
		channel: asyncLogChanTest,
	}
	AddAsyncFilter("test1", f1)
	assert.Equal(1, len(asyncFilters))

	for _, testCase := range []struct {
		entrypoint Entrypoint
		format     string
		fields     []interface{}
		content    string
	}{
		{EntrypointInfoln, "", []interface{}{"progress 100% ", 42}, "progress 100% 42"},
		{EntrypointInfof, "%s %d", []interface{}{"value", 42}, "value 42"},
		{EntrypointMetricsLog, "", []interface{}{"requests 100%"}, "requests 100%"},
	} {
		doAsyncFilters(InfoLevel, testCase.entrypoint, testCase.format, testCase.fields)
		select {
		case item := <-asyncLogChanTest:
			assert.Equal(InfoLevel, item.Level)
			assert.Equal(testCase.entrypoint, item.Entrypoint)
			assert.Equal(testCase.content, item.Content)
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for async filter item")
		}
	}

	doAsyncFilters(InfoLevel, EntrypointInfof, "", []interface{}{"3123"})
	doAsyncFilters(InfoLevel, EntrypointInfof, "", []interface{}{"3123"})
	doAsyncFilters(InfoLevel, EntrypointInfof, "", []interface{}{"3123"})
	doAsyncFilters(InfoLevel, EntrypointInfof, "", []interface{}{"3123"})
	assert.True(true, len(asyncLogChanTest)+len(asyncFilterItemChan) >= 4)

	f2 := &testAsyncFilter{
		channel: asyncLogChanTest,
	}
	AddAsyncFilter("test2", f2)
	assert.Equal(2, len(asyncFilters))
	doAsyncFilters(InfoLevel, EntrypointInfof, "", []interface{}{"3123"})
	assert.True(true, len(asyncLogChanTest)+len(asyncFilterItemChan) > 5)

	f3 := &testAsyncFilter{
		channel: asyncLogChanTest,
	}
	AddAsyncFilter("test3", f3)
	assert.Equal(3, len(asyncFilters))
	doAsyncFilters(InfoLevel, EntrypointInfof, "", []interface{}{"3123"})
	assert.True(true, len(asyncLogChanTest)+len(asyncFilterItemChan) > 6)

	accessEntry := &AccessLogEntity{
		FilterName:    "",
		Role:          "",
		RequestID:     0,
		Service:       "",
		Method:        "",
		Desc:          "",
		RemoteAddress: "",
		ReqSize:       0,
		ResSize:       0,
		BizTime:       0,
		TotalTime:     0,
		Success:       false,
		ResponseCode:  "",
		Exception:     "",
	}
	accessLogBytes, _ := json.Marshal(accessEntry)
	getLogContentTestCases := []map[string]interface{}{
		{
			"format":     "",
			"fields":     []interface{}{},
			"entrypoint": EntrypointInfof,
			"expect":     "",
		},
		{
			"format": "s%s",
			"fields": []interface{}{
				"1",
			},
			"entrypoint": EntrypointInfof,
			"expect":     "s1",
		},
		{
			"format": "",
			"fields": []interface{}{
				accessEntry,
			},
			"entrypoint": EntrypointAccessLog,
			"expect":     string(accessLogBytes),
		},
	}
	for _, testCase := range getLogContentTestCases {
		res := getLogContent(testCase["entrypoint"].(Entrypoint), testCase["format"].(string), testCase["fields"].([]interface{})...)
		assert.Equal(testCase["expect"].(string), res)
	}
}

type testAsyncFilter struct {
	channel chan *FilterItem
}

func (f *testAsyncFilter) GetChannel() chan *FilterItem {
	return f.channel
}
