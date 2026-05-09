package feishu

import "github.com/lxt507/alertmanager-webhook/model"

type IBot interface {
	Send(*model.WebhookMessage) error
	GetSecret() string
}
