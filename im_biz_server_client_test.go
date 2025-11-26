package ImSDK

import (
	"context"
	"fmt"
	"testing"

	JSON "github.com/litecodex/go-common/json_util"
)

func TestQueryUsers(t *testing.T) {
	client := NewIMBizServerClient(&CreateImWsClientParam{
		// 内网服务器配置
		ServerConfig: &ServerConfig{
			Endpoint: "http://localhost:8115",
		},
		// 走代理的服务器配置
		ProxyServerConfig: &ServerConfig{
			Endpoint:  "https://localhost:8080/mid-auth-proxy",
			AppID:     "xxx",
			AppSecret: "xxx",
		},
	})

	users, _ := client.GetUsers(context.TODO(), int64(77518866), &Options{
		UseProxyServer: false, // 可选配置，强制走代理服务
	})
	fmt.Println(JSON.MustStringify(users))
}
