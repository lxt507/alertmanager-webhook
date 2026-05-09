package webhook

import (
	"github.com/lxt507/alertmanager-webhook/model"
)

// WebhookSender 定义 webhook 发送器接口
type WebhookSender interface {
	// Name 返回平台名称
	Name() string

	// Send 发送告警消息
	Send(message *model.WebhookMessage) error

	// Validate 验证配置是否有效
	Validate() error
}

// WebhookSenderFactory Webhook 发送器工厂接口
type WebhookSenderFactory interface {
	Create(config map[string]interface{}) (WebhookSender, error)
}
