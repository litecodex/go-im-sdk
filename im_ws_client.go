package ImSDK

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/google/uuid"
	ProxySDK "github.com/litecodex/go-proxy-sdk"
)

type ImWsClient struct {
	ImHttpClient      *ImHttpClient                   // 直连im服务发消息
	ProxyHttpClient   *ProxySDK.ProxyServerHttpClient // 走代理服务
	SystemManagerImId int64
}

func NewImWsClient(param *CreateImWsClientParam) *ImWsClient {
	imWsClient := &ImWsClient{}

	// 内网直连服务
	internalServerConfig := param.ServerConfig
	if internalServerConfig != nil && internalServerConfig.Endpoint != "" {
		imHttpClient := NewImHttpClient(internalServerConfig.Endpoint, internalServerConfig.AppID, internalServerConfig.AppSecret)
		imWsClient.ImHttpClient = imHttpClient
	}

	// 外网代理服务
	proxyServerConfig := param.ProxyServerConfig
	if proxyServerConfig != nil && proxyServerConfig.Endpoint != "" {
		proxyClient := ProxySDK.NewProxyServerHttpClient(proxyServerConfig.Endpoint, proxyServerConfig.AppID, proxyServerConfig.AppSecret)
		imWsClient.ProxyHttpClient = proxyClient
	}

	imWsClient.SystemManagerImId = param.SystemManagerImId
	return imWsClient
}

// 发送通知类型消息
func (thiz *ImWsClient) SendNotice(ctx context.Context, reqData *WsNoticeRequest, options *Options) (map[string]interface{}, error) {
	serverType, err := thiz.selectServer(options)
	if err != nil {
		// 没找到目标服务器
		return nil, err
	}

	if serverType == ServerInternal {
		// 内网直连服务
		return thiz.ImHttpClient.Post("/open-api/ws-notice", mustParseToMap(reqData), nil)
	} else if serverType == ServerProxy {
		// 外网走代理服务
		return thiz.ProxyHttpClient.Post("im-server", "/api/v1/open-api/ws-notice", reqData)
	}
	return nil, nil
}

func (thiz *ImWsClient) SendMessage(ctx context.Context, param *WsMsgRequest, options *Options) (map[string]interface{}, error) {
	serverType, err := thiz.selectServer(options)
	if err != nil {
		// 没找到目标服务器
		return nil, err
	}
	if param.TalkMode != "1" && param.TalkMode != "2" {
		return nil, errors.New("无效的talkeMode，1-群聊，2-私聊，只能从1或2选")
	}
	if param.Data == "" {
		return nil, errors.New("Data不能为空")
	}
	if param.Type == "" {
		return nil, errors.New("Type不能为空")
	}
	if len(param.Type) > 25 {
		return nil, errors.New("Type最大长度25")
	}
	if param.RequestId == "" {
		u := uuid.New()
		param.RequestId = strings.ReplaceAll(u.String(), "-", "")
	}
	msg := make(map[string]interface{})
	err = json.Unmarshal([]byte(param.Data), &msg)
	if err != nil {
		return nil, errors.New("data字段，必须是json格式，map对象类型")
	}
	msg["type"] = param.Type
	reqData := make(map[string]interface{})
	reqData["requestId"] = param.RequestId
	reqData["senderId"] = param.SenderId
	reqData["receiverId"] = param.ReceiverId
	reqData["talkMode"] = param.TalkMode
	reqData["data"] = mustStringify(msg)

	if serverType == ServerInternal {
		// 内网直连服务
		return thiz.ImHttpClient.Post("/open-api/ws-msg", reqData, nil)
	} else if serverType == ServerProxy {
		// 外网走代理服务
		return thiz.ProxyHttpClient.Post("im-server", "/api/v1/open-api/ws-msg", reqData)
	}
	return nil, nil
}

// 选一个服务
func (thiz *ImWsClient) selectServer(options *Options) (string, error) {
	if options != nil && options.UseProxyServer {
		// 强制指定使用代理服务
		if thiz.ProxyHttpClient == nil {
			return "", errors.New("ImWsClient.ProxyHttpClient未初始化完成，请提供ProxyServerConfig信息")
		}
		return ServerProxy, nil
	} else {
		// 自动选择一个服务器
		if thiz.ImHttpClient != nil {
			// 优先选内网服务
			return ServerInternal, nil
		}
		if thiz.ProxyHttpClient != nil {
			// 没有内网服务选默认服务
			return ServerProxy, nil
		}
	}
	return "", errors.New("ImWsClient未初始化完成，请检查配置信息")
}

// 使用系统管理员发送消息. 系统管理员ID必须在NewImWsClient()时设置
func (thiz *ImWsClient) SendMessageBySystemManager(ctx context.Context, param *WsMsgRequest, options *Options) (map[string]interface{}, error) {
	if thiz.SystemManagerImId <= 0 {
		return nil, errors.New("系统管理员ID未设置")
	}
	param.SenderId = thiz.SystemManagerImId
	return thiz.SendMessage(ctx, param, options)
}

// 使用系统管理员发送通知. 系统管理员ID必须在NewImWsClient()时设置
func (thiz *ImWsClient) SendNoticeBySystemManager(ctx context.Context, param *WsNoticeRequest, options *Options) (map[string]interface{}, error) {
	if thiz.SystemManagerImId <= 0 {
		return nil, errors.New("系统管理员ID未设置")
	}
	param.SenderId = thiz.SystemManagerImId
	return thiz.SendNotice(ctx, param, options)
}

func mustParseToMap(obj interface{}) map[string]interface{} {
	var result map[string]interface{}
	if jsonString, ok := obj.(string); ok {
		// 使用 json.Unmarshal 将 JSON 字符串解析到 map 中
		err := json.Unmarshal([]byte(jsonString), &result)
		if err != nil {
			panic(err)
		}
		return result
	} else {
		mustParse(mustStringify(obj), &result)
		return result
	}
}

func mustParse(jsonString string, result interface{}) {
	err := json.Unmarshal([]byte(jsonString), &result)
	if err != nil {
		panic(err)
	}
}

func mustStringify(data interface{}) string {
	result, err := stringify(data)
	if err != nil {
		panic(err)
	}
	return result
}

func stringify(data interface{}) (string, error) {
	if str, isString := data.(string); isString {
		return str, nil
	}
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	return string(jsonBytes), nil
}
