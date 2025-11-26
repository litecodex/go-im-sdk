package ImSDK

const ServerInternal = "internal"
const ServerProxy = "proxy"
const TalkModeP2P = "1" // 私聊
const TalkModeP2G = "2" // 群聊
const MsgTypeText = "text"

type ServerConfig struct {
	Endpoint  string // 服务器地址
	AppID     string // 签名验签用到
	AppSecret string // 签名验签用到
}

type CreateImWsClientParam struct {
	ServerConfig      *ServerConfig // 内网直连
	ProxyServerConfig *ServerConfig // 走代理
	SystemManagerImId int64         // 超级管理员ID，选填
}

type WsNoticeRequest struct {
	RequestId   string `json:"requestId"`   // 全局唯一id防止消息重发
	SenderId    int64  `json:"senderId"`    // 发送人
	ReceiverId  int64  `json:"receiverId"`  // 消息接收人
	Data        string `json:"data"`        // 消息体，一般是json结构，传递给客户端的
	NoticeType  string `json:"noticeType"`  // 自定义的通知类型，客户端显示消息时，需要知道消息类型
	Persistence bool   `json:"persistence"` // 是否持久化，不填默认是持久化的
}

type WsMsgRequest struct {
	RequestId  string `json:"requestId"`  // 全局唯一id防止消息重发
	SenderId   int64  `json:"senderId"`   // 发送人
	ReceiverId int64  `json:"receiverId"` // 消息接收人
	TalkMode   string `json:"talkMode"`   // 1-私聊，2-群聊
	Type       string `json:"type"`       // msgType，自定义，需要和前端约定好，最长25个字符
	Data       string `json:"data"`       // json结构的字符串，传给前端的
}

type Options struct {
	UseProxyServer bool // 强制走代理服务
}

type ImUser struct {
	ImId     int64  `json:"imId"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}
