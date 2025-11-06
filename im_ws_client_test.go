package ImSDK

import (
	"context"
	"fmt"
	"testing"
	"time"

	JSON "github.com/litecodex/go-common/json_util"
)

func TestSendNoticeMsg(t *testing.T) {
	wsClient := NewImWsClient(&CreateImWsClientParam{
		// 内网服务器配置
		ServerConfig: &ServerConfig{
			Endpoint: "http://localhost:8080/1/api/v1",
		},
		// 走代理的服务器配置
		ProxyServerConfig: &ServerConfig{
			Endpoint:  "https://localhost:8080/mid-auth-proxy",
			AppID:     "xxx",
			AppSecret: "xxx",
		},
	})

	msg := map[string]interface{}{
		"content": "Hello",
	}
	wsClient.SendMessage(context.TODO(), &WsMsgRequest{
		RequestId:  fmt.Sprintf("test|%d", time.Now().Unix()), // 全局唯一id，用于防止消息重发
		SenderId:   77524023,                                  // 超级管理员
		ReceiverId: 77518866,
		TalkMode:   TalkModeP2P,             // 私聊
		Data:       JSON.MustStringify(msg), // 内容
		Type:       MsgTypeText,
	}, &Options{
		UseProxyServer: false, // 可选配置，强制走代理服务
	})
}
