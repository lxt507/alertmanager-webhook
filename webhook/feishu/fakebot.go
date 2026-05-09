package feishu

import "github.com/lxt507/alertmanager-webhook/model"

type FakeBot struct {
	SecretKey string
}

func (f FakeBot) Send(*model.WebhookMessage) error {
	return nil
}

func (f FakeBot) GetSecret() string {
	return f.SecretKey
}
