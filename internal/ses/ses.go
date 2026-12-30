package ses

import (
	"context"
	"errors"
	"net/mail"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
	"github.com/aws/aws-sdk-go-v2/service/sns"

	"github.com/azuradara/notorgo/internal/amazon"
	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/email"
)

const messageTag = "message_id"

type Config struct {
	Region           string `json:"region" pattern:"^[a-z0-9-]{1,32}$" doc:"AWS region, e.g. eu-central-1"`
	AccessKeyID      string `json:"access_key_id,omitempty" maxLength:"128" doc:"The credentials of the server are used without it"`
	ConfigurationSet string `json:"configuration_set,omitempty" pattern:"^[A-Za-z0-9_-]{0,64}$"`
	TopicARN         string `json:"topic_arn,omitempty" maxLength:"2048" doc:"The SNS topic that gets the events of the configuration set"`
}

func (c *Config) Account() email.Account { return email.Account{Server: "ses", User: c.AccessKeyID} }

type Sender struct {
	client *sesv2.Client
	topics *sns.Client
	*Config
}

func (c *Config) Connect(ctx context.Context, secret string) (email.Provider, error) {
	cfg, err := amazon.Config(ctx, c.Region, c.AccessKeyID, secret)
	if err != nil {
		return nil, err
	}

	return &Sender{client: sesv2.NewFromConfig(cfg), topics: sns.NewFromConfig(cfg), Config: c}, nil
}

func (s *Sender) Check(ctx context.Context) error {
	if _, err := s.client.GetAccount(ctx, &sesv2.GetAccountInput{}); err != nil {
		return err
	}

	if s.ConfigurationSet == "" {
		return nil
	}

	_, err := s.client.GetConfigurationSetEventDestinations(ctx, &sesv2.GetConfigurationSetEventDestinationsInput{
		ConfigurationSetName: &s.ConfigurationSet,
	})
	return err
}

func (s *Sender) Limits(ctx context.Context) (delivery.Limits, error) {
	account, err := s.client.GetAccount(ctx, &sesv2.GetAccountInput{})
	if err != nil {
		return delivery.Limits{}, err
	}

	return limits(account.SendQuota), nil
}

func limits(quota *types.SendQuota) delivery.Limits {
	l := delivery.Limits{PerSecond: max(int64(quota.MaxSendRate), 1)}
	if quota.Max24HourSend >= 0 {
		l.Quotas = []delivery.Quota{{
			Daily:   int64(quota.Max24HourSend),
			Sent:    int64(quota.SentLast24Hours),
			Account: true,
		}}
	}

	return l
}

func (s *Sender) Send(ctx context.Context, m delivery.Message) (string, error) {
	input := &sesv2.SendEmailInput{
		ReplyToAddresses: encode(m.ReplyTo...),
		FromEmailAddress: aws.String(encode(m.From)[0]),
		Destination: &types.Destination{
			ToAddresses:  encode(m.To...),
			CcAddresses:  encode(m.Cc...),
			BccAddresses: encode(m.Bcc...),
		},
		Content: &types.EmailContent{Simple: simpleMessage(m)},
	}
	if s.ConfigurationSet != "" {
		input.ConfigurationSetName = &s.ConfigurationSet
	}

	if m.ID != "" {
		input.EmailTags = []types.MessageTag{{Name: aws.String(messageTag), Value: &m.ID}}
	}

	sent, err := s.client.SendEmail(ctx, input)
	if err != nil {
		return "", sendError(err)
	}

	return aws.ToString(sent.MessageId), nil
}

func simpleMessage(m delivery.Message) *types.Message {
	message := &types.Message{Subject: content(m.Subject), Body: &types.Body{}}
	if m.HTML != "" {
		message.Body.Html = content(m.HTML)
	}

	if m.Text != "" {
		message.Body.Text = content(m.Text)
	}

	for name, value := range m.Headers {
		message.Headers = append(message.Headers, types.MessageHeader{Name: aws.String(name), Value: aws.String(value)})
	}

	for _, a := range m.Attachments {
		file := types.Attachment{
			FileName:    aws.String(a.Filename),
			RawContent:  a.Content,
			ContentType: aws.String(a.ContentType),
		}
		if a.ContentID != "" {
			file.ContentId = aws.String(a.ContentID)
			file.ContentDisposition = types.AttachmentContentDispositionInline
		}

		message.Attachments = append(message.Attachments, file)
	}

	return message
}

func content(s string) *types.Content {
	return &types.Content{Data: aws.String(s), Charset: aws.String("UTF-8")}
}

func encode(addresses ...string) []string {
	encoded := make([]string, len(addresses))
	for i, address := range addresses {
		encoded[i] = address
		if parsed, err := mail.ParseAddress(address); err == nil {
			encoded[i] = parsed.String()
		}
	}

	return encoded
}

func sendError(err error) error {
	if _, ok := errors.AsType[*types.MessageRejected](err); ok {
		return delivery.RejectedError{Err: err}
	}

	if _, ok := errors.AsType[*types.BadRequestException](err); ok {
		return delivery.RejectedError{Err: err}
	}

	if _, ok := errors.AsType[*types.TooManyRequestsException](err); ok {
		return delivery.ThrottledError{Err: err, Wait: 10 * time.Second}
	}

	return err
}
