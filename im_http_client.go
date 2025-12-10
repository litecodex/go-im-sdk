package ImSDK

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

type ImHttpClient struct {
	Endpoint  string
	AppKey    string
	AppSecret string
}

func NewImHttpClient(endpoint, appKey, appSecret string) *ImHttpClient {
	if strings.HasSuffix(endpoint, "/") {
		// 结尾不能有/
		endpoint = strings.TrimSuffix(endpoint, "/")
	}
	return &ImHttpClient{
		Endpoint:  endpoint,
		AppKey:    appKey,
		AppSecret: appSecret,
	}
}

func (c *ImHttpClient) Post(path string, data map[string]interface{}, customHeaders map[string]string) (map[string]interface{}, error) {
	reqURL := c.Endpoint + path

	// 构造请求体并排序签名
	requestBody := make(map[string]interface{})
	if data != nil {
		for k, v := range data {
			requestBody[k] = v
		}
	}
	requestBody["appKey"] = c.AppKey
	requestBody["nonce"] = strconv.FormatInt(time.Now().UnixNano(), 10)

	// 生成签名
	keys := make([]string, 0, len(requestBody))
	for k := range requestBody {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var signContent string
	for _, k := range keys {
		signContent += mustToString(requestBody[k])
	}
	signContent += c.AppSecret

	hash := md5.Sum([]byte(signContent))
	requestBody["sign"] = hex.EncodeToString(hash[:])

	reqBytes, err := json.Marshal(requestBody)
	if err != nil {
		return nil, err
	}

	// 发送请求
	req, err := http.NewRequest("POST", reqURL, bytes.NewBuffer(reqBytes))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	if customHeaders != nil {
		for k, v := range customHeaders {
			req.Header.Set(k, v)
		}
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("请求IM API出现异常: %v\n", err)
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	log.Printf("请求IM Api: url: %s --- request: %s --- response: %s", reqURL, string(reqBytes), string(body))

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func mustToString(obj interface{}) string {
	if obj == nil {
		return ""
	}

	switch v := obj.(type) {
	case string:
		return obj.(string)
	case int:
		return fmt.Sprintf("%d", v)
	case int8:
		return fmt.Sprintf("%d", v)
	case int16:
		return fmt.Sprintf("%d", v)
	case int32:
		return fmt.Sprintf("%d", v)
	case int64:
		return fmt.Sprintf("%d", v)
	case uint:
		return fmt.Sprintf("%d", v)
	case uint8:
		return fmt.Sprintf("%d", v)
	case uint16:
		return fmt.Sprintf("%d", v)
	case uint32:
		return fmt.Sprintf("%d", v)
	case uint64:
		return fmt.Sprintf("%d", v)
	case float32:
		return fmt.Sprintf("%f", v)
	case float64:
		return fmt.Sprintf("%f", v)
	case bool:
		return fmt.Sprintf("%t", v)
	default:
		// 对于未知类型，使用 JSON 序列化。序列化失败后会抛异常
		jsonBytes, err := json.Marshal(obj)
		if err != nil {
			return ""
		}
		return string(jsonBytes)
	}
}
