package provider

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"encoding/json/jsontext"
	json "encoding/json/v2"
)

// InspectFileRaw 流式读取 Provider 里的原始服务器地址，不做脱敏。
//
// InspectFile 走 displayServer，把 IP 打码成 140.83.*.*、域名换成 *.example.com，
// 对外展示安全，但没法拿地址去查归属国家。
// 节点国旗这类本机内部功能需要真实地址，所以这里另开一条读取路径。
// 这个函数不要直接暴露给对外 API。
func InspectFileRaw(ctx context.Context, path string, count int) ([]NodeSummary, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	count = min(max(count, 0), 4096)
	summaries := make([]NodeSummary, 0, count)
	err = walkFileRawSummaries(ctx, file, count, func(summary NodeSummary) bool {
		summaries = append(summaries, summary)
		return true
	})
	if err != nil {
		return nil, err
	}
	slices.SortFunc(summaries, compareSummary)
	return summaries, nil
}

// walkFileRawSummaries 与 walkFileSummaries 相同的解析流程，但保留原始 server。
func walkFileRawSummaries(ctx context.Context, reader io.Reader, count int, visit func(NodeSummary) bool) error {
	decoder := jsontext.NewDecoder(reader)
	token, err := decoder.ReadToken()
	if err != nil {
		return err
	}
	if token.Kind() != jsontext.KindBeginObject {
		return errors.New("provider document must be a JSON object")
	}
	seenSections := make(map[string]struct{}, 2)
	seenTags := make(map[string]struct{}, count)
	var fields summaryFields
	for decoder.PeekKind() != jsontext.KindEndObject {
		if err := ctx.Err(); err != nil {
			return err
		}
		nameToken, err := decoder.ReadToken()
		if err != nil {
			return err
		}
		name := nameToken.String()
		if _, exists := seenSections[name]; exists {
			return fmt.Errorf("duplicate provider field %q", name)
		}
		seenSections[name] = struct{}{}
		if name != "outbounds" && name != "endpoints" {
			return fmt.Errorf("unsupported provider field %q", name)
		}
		begin, err := decoder.ReadToken()
		if err != nil {
			return err
		}
		if begin.Kind() != jsontext.KindBeginArray {
			return fmt.Errorf("provider field %q must be an array", name)
		}
		for decoder.PeekKind() != jsontext.KindEndArray {
			if err := ctx.Err(); err != nil {
				return err
			}
			fields = summaryFields{}
			if err := json.UnmarshalDecode(decoder, &fields); err != nil {
				return err
			}
			if strings.TrimSpace(fields.Type) == "" {
				return fmt.Errorf("%s node is missing type", name)
			}
			if err := validateTag(fields.Tag, seenTags); err != nil {
				return fmt.Errorf("%s node: %w", name, err)
			}
			summary := NodeSummary{Tag: fields.Tag, Protocol: fields.Type}
			if name == "outbounds" {
				summary.Server = strings.TrimSpace(fields.Server)
				summary.Port = fields.ServerPort
			}
			if !visit(summary) {
				return nil
			}
		}
		if _, err := decoder.ReadToken(); err != nil {
			return err
		}
	}
	if _, err := decoder.ReadToken(); err != nil {
		return err
	}
	if _, err := decoder.ReadToken(); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("provider document contains multiple JSON values")
		}
		return err
	}
	return nil
}
