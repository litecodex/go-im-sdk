package ImSDK

import (
	"context"
	"errors"
	"fmt"
	"log"

	ProxySDK "github.com/litecodex/go-proxy-sdk"
)

type IMBizServerClient struct {
	BizClient       *ImHttpClient                   // 直连im服务发消息
	ProxyHttpClient *ProxySDK.ProxyServerHttpClient // 走代理服务
}

func NewIMBizServerClient(param *CreateImWsClientParam) *IMBizServerClient {
	imWsClient := &IMBizServerClient{}

	// 内网直连服务
	internalServerConfig := param.ServerConfig
	if internalServerConfig != nil && internalServerConfig.Endpoint != "" {
		imHttpClient := NewImHttpClient(internalServerConfig.Endpoint, internalServerConfig.AppID, internalServerConfig.AppSecret)
		imWsClient.BizClient = imHttpClient
	}

	// 外网代理服务
	proxyServerConfig := param.ProxyServerConfig
	if proxyServerConfig != nil && proxyServerConfig.Endpoint != "" {
		proxyClient := ProxySDK.NewProxyServerHttpClient(proxyServerConfig.Endpoint, proxyServerConfig.AppID, proxyServerConfig.AppSecret)
		imWsClient.ProxyHttpClient = proxyClient
	}

	return imWsClient
}
func (thiz *IMBizServerClient) GetUsers(ctx context.Context, imId int64, options *Options) (*ImUser, error) {
	imIds := []int64{imId}
	users, err := thiz.BatchQueryUsers(ctx, imIds, options)
	if err != nil {
		return nil, err
	}
	if users == nil {
		return nil, nil
	}
	if len(users) > 0 {
		return users[0], nil
	}
	return nil, nil
}

func (thiz *IMBizServerClient) BatchQueryUsers(ctx context.Context, imIds []int64, options *Options) ([]*ImUser, error) {
	serverType, err := thiz.selectServer(options)
	if err != nil {
		return nil, err
	}
	param := map[string]interface{}{
		"userIds": imIds,
	}
	var rsp map[string]interface{}
	if serverType == ServerInternal {
		rsp, err = thiz.BizClient.Post("/internal-api/users/simple-info/query", param, nil)
	} else if serverType == ServerProxy {
		// 外网走代理服务
		rsp, err = thiz.ProxyHttpClient.Post("im-biz-server", "/internal-api/users/simple-info/query", param)
	}
	if err != nil {
		return nil, err
	}
	imUsers := convertRspToImUsers(rsp)
	return imUsers, nil
}

func convertRspToImUsers(rsp map[string]interface{}) []*ImUser {
	users := make([]*ImUser, 0)
	if rsp == nil {
		return users
	}

	raw, ok := rsp["data"].([]interface{})
	if !ok {
		log.Printf("convertRspToImUsers: invalid data field: %#v", rsp["data"])
		return users
	}

	for _, v := range raw {
		m, ok := v.(map[string]interface{})
		if !ok {
			log.Printf("convertRspToImUsers: invalid item: %#v", v)
			continue
		}

		idFloat, ok := m["user_id"].(float64)
		if !ok {
			log.Printf("convertRspToImUsers: invalid user_id: %#v", m["user_id"])
			continue
		}

		users = append(users, &ImUser{
			ImId:     int64(idFloat),
			Nickname: fmt.Sprintf("%v", m["nickname"]),
			Avatar:   fmt.Sprintf("%v", m["avatar"]),
		})
	}

	return users
}

func (thiz *IMBizServerClient) selectServer(options *Options) (string, error) {
	if options != nil && options.UseProxyServer {
		// 强制指定使用代理服务
		if thiz.ProxyHttpClient == nil {
			return "", errors.New("ImWsClient.ProxyHttpClient未初始化完成，请提供ProxyServerConfig信息")
		}
		return ServerProxy, nil
	} else {
		// 自动选择一个服务器
		if thiz.BizClient != nil {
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
