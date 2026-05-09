package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	var jsonStr string
	for _, arg := range os.Args[1:] {
		if strings.HasPrefix(arg, "-json=") {
			jsonStr = strings.TrimPrefix(arg, "-json=")
			jsonStr = strings.TrimSpace(jsonStr)
		}
	}

	if jsonStr == "" {
		printUsage()
		os.Exit(1)
	}

	records, err := parseESResponse(jsonStr)
	if err != nil {
		fmt.Printf("❌ 解析ES结果失败: %v\n", err)
		os.Exit(1)
	}

	if len(records) == 0 {
		fmt.Println("❌ 未找到数据记录")
		os.Exit(1)
	}

	fields := discoverFields(records)
	if len(fields) == 0 {
		fmt.Println("❌ 未发现有效字段")
		os.Exit(1)
	}

	csvContent := generateCSV(records, fields)
	fmt.Printf("✅ 解析完成，共 %d 条记录，%d 个字段\n", len(records), len(fields))
	fmt.Println(csvContent)
}

func printUsage() {
	fmt.Println("Usage: es-result-parse -json=<ES查询结果JSON>")
	fmt.Println("Example: es-result-parse -json='{\"hits\":{\"hits\":[{\"_source\":{\"field1\":\"value1\"}}]}}'")
	fmt.Println("\n参数说明:")
	fmt.Println("  -json: ES查询结果JSON字符串，支持标准ES响应格式")
	fmt.Println("\n输出格式:")
	fmt.Println("  CSV格式，第一行为字段名，后续行为数据")
}

func parseESResponse(jsonStr string) ([]map[string]interface{}, error) {
	var resp struct {
		Hits struct {
			Hits []struct {
				Source map[string]interface{} `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err := json.Unmarshal([]byte(jsonStr), &resp); err == nil {
		if len(resp.Hits.Hits) == 0 {
			return nil, fmt.Errorf("ES响应中未找到数据记录（hits数组为空）")
		}
		records := make([]map[string]interface{}, 0, len(resp.Hits.Hits))
		for _, hit := range resp.Hits.Hits {
			if hit.Source != nil {
				records = append(records, hit.Source)
			}
		}
		if len(records) == 0 {
			return nil, fmt.Errorf("ES响应中所有记录的_source字段都为空")
		}
		return records, nil
	}

	var hits []struct {
		Source map[string]interface{} `json:"_source"`
	}
	if err := json.Unmarshal([]byte(jsonStr), &hits); err == nil {
		if len(hits) == 0 {
			return nil, fmt.Errorf("ES响应中未找到数据记录（数组为空）")
		}
		records := make([]map[string]interface{}, 0, len(hits))
		for _, hit := range hits {
			if hit.Source != nil {
				records = append(records, hit.Source)
			}
		}
		if len(records) == 0 {
			return nil, fmt.Errorf("ES响应中所有记录的_source字段都为空")
		}
		return records, nil
	}

	return nil, fmt.Errorf("无法解析ES响应格式，请确认输入为标准ES搜索返回JSON")
}

func discoverFields(records []map[string]interface{}) []string {
	fieldSet := make(map[string]bool)
	for _, record := range records {
		for field := range record {
			fieldSet[field] = true
		}
	}
	fields := make([]string, 0, len(fieldSet))
	for field := range fieldSet {
		fields = append(fields, field)
	}
	sort.Strings(fields)
	return fields
}

func generateCSV(records []map[string]interface{}, fields []string) string {
	var buf bytes.Buffer
	buf.WriteString(strings.Join(fields, ","))
	buf.WriteString("\n")
	for _, record := range records {
		values := make([]string, len(fields))
		for i, field := range fields {
			values[i] = formatCSVValue(record[field])
		}
		buf.WriteString(strings.Join(values, ","))
		buf.WriteString("\n")
	}
	return buf.String()
}

func formatCSVValue(val interface{}) string {
	if val == nil {
		return ""
	}
	switch v := val.(type) {
	case string:
		return escapeCSV(v)
	case float64:
		return formatFloat(v)
	case bool:
		return strconv.FormatBool(v)
	case []interface{}:
		if len(v) == 1 {
			if s, ok := v[0].(string); ok {
				return escapeCSV(s)
			}
		}
		b, err := json.Marshal(v)
		if err != nil {
			return escapeCSV(fmt.Sprintf("%v", v))
		}
		return escapeCSV(string(b))
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return escapeCSV(fmt.Sprintf("%v", v))
		}
		return escapeCSV(string(b))
	}
}

func formatFloat(v float64) string {
	if v == 0 {
		return "0"
	}
	if v == float64(int64(v)) && v < 1e15 {
		return strconv.FormatInt(int64(v), 10)
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func escapeCSV(s string) string {
	if strings.Contains(s, ",") || strings.Contains(s, "\"") || strings.Contains(s, "\n") {
		return "\"" + strings.ReplaceAll(s, "\"", "\"\"") + "\""
	}
	return s
}