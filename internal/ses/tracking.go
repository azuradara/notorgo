package ses

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/arn"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
	"github.com/aws/aws-sdk-go-v2/service/sns"
	snstypes "github.com/aws/aws-sdk-go-v2/service/sns/types"

	"github.com/azuradara/notorgo/internal/email"
)

const (
	resourceName   = "notorgo"
	deliveryPolicy = `{"http":{"defaultHealthyRetryPolicy":{"numRetries":12,"minDelayTarget":20,"maxDelayTarget":300,"backoffFunction":"linear"}}}`
)

func (s *Sender) Status(ctx context.Context, url string) (email.Status, error) {
	account, err := s.client.GetAccount(ctx, &sesv2.GetAccountInput{})
	if err != nil {
		return email.Status{}, err
	}

	s.ConfigurationSet = cmp.Or(s.ConfigurationSet, resourceName)
	events, tracking := s.eventStatus(ctx, url+Path)
	return email.Status{
		Limits:   limits(account.SendQuota),
		Sandbox:  !account.ProductionAccessEnabled,
		Paused:   !account.SendingEnabled,
		Events:   events,
		Tracking: tracking,
	}, nil
}

func (s *Sender) eventStatus(ctx context.Context, endpoint string) (string, email.Tracking) {
	current, err := s.eventSetup(ctx)
	if _, missing := errors.AsType[*types.NotFoundException](err); missing {
		return email.Missing, email.Tracking{}
	}

	if err != nil {
		return email.Unknown, email.Tracking{}
	}

	if !current.linked || !current.enabled {
		return email.Missing, current.Tracking
	}

	return s.subscriptionStatus(ctx, endpoint), current.Tracking
}

func (s *Sender) subscriptionStatus(ctx context.Context, endpoint string) string {
	pages := sns.NewListSubscriptionsByTopicPaginator(s.topics, &sns.ListSubscriptionsByTopicInput{TopicArn: &s.TopicARN})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if topicMissing(err) {
			return email.Missing
		}

		if err != nil {
			return email.Unknown
		}

		for _, subscription := range page.Subscriptions {
			if aws.ToString(subscription.Endpoint) != endpoint {
				continue
			}

			if strings.HasPrefix(aws.ToString(subscription.SubscriptionArn), "arn:") {
				return email.Connected
			}

			return email.Pending
		}
	}

	return email.Missing
}

type eventSetup struct {
	email.Tracking
	destination string
	events      []types.EventType
	linked      bool
	enabled     bool
}

func (s *Sender) eventSetup(ctx context.Context) (eventSetup, error) {
	set, err := s.client.GetConfigurationSet(ctx, &sesv2.GetConfigurationSetInput{ConfigurationSetName: &s.ConfigurationSet})
	if err != nil {
		return eventSetup{}, err
	}

	all, err := s.client.GetConfigurationSetEventDestinations(ctx, &sesv2.GetConfigurationSetEventDestinationsInput{
		ConfigurationSetName: &s.ConfigurationSet,
	})
	if err != nil {
		return eventSetup{}, err
	}

	destination, linked := s.findDestination(all.EventDestinations)
	current := eventSetup{
		destination: aws.ToString(destination.Name),
		events:      destination.MatchingEventTypes,
		linked:      linked,
		enabled:     destination.Enabled,
	}
	current.Opens = slices.Contains(current.events, types.EventTypeOpen)
	current.Clicks = slices.Contains(current.events, types.EventTypeClick)
	if set.TrackingOptions != nil {
		current.Domain = aws.ToString(set.TrackingOptions.CustomRedirectDomain)
	}

	return current, nil
}

func (s *Sender) findDestination(destinations []types.EventDestination) (destination types.EventDestination, linked bool) {
	for _, d := range destinations {
		if s.TopicARN != "" && d.SnsDestination != nil && aws.ToString(d.SnsDestination.TopicArn) == s.TopicARN {
			return d, true
		}
	}

	for _, d := range destinations {
		if aws.ToString(d.Name) == resourceName {
			return d, false
		}
	}

	return types.EventDestination{}, false
}

func (s *Sender) Prepare(ctx context.Context, url string, tracking email.Tracking) error {
	if !strings.HasPrefix(url, "https:") {
		return errors.New("events need an APP_URL with https that AWS can reach")
	}

	if err := s.checkTrackingDomain(ctx, tracking.Domain); err != nil {
		return err
	}

	s.ConfigurationSet = cmp.Or(s.ConfigurationSet, resourceName)
	if err := s.createConfigurationSet(ctx); err != nil {
		return err
	}

	current, err := s.eventSetup(ctx)
	if err != nil {
		return err
	}

	topicARN, err := s.prepareTopic(ctx, current.linked)
	if err != nil {
		return err
	}

	if topicARN != s.TopicARN {
		s.TopicARN = topicARN
		current, err = s.eventSetup(ctx)
		if err != nil {
			return err
		}
	}

	if tracking.Domain != current.Domain {
		if err := s.saveTrackingDomain(ctx, tracking.Domain); err != nil {
			return err
		}
	}

	return s.saveDestination(ctx, current, tracking)
}

func (s *Sender) checkTrackingDomain(ctx context.Context, domain string) error {
	if domain == "" {
		return nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodHead, "https://"+domain+"/favicon.ico", nil)
	if err != nil {
		return err
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}

	_ = res.Body.Close()
	if res.Header.Get("X-Amz-Ses-Region") != s.Region {
		return errors.New("the tracking domain does not lead to SES in " + s.Region)
	}

	return nil
}

func (s *Sender) createConfigurationSet(ctx context.Context) error {
	_, err := s.client.CreateConfigurationSet(ctx, &sesv2.CreateConfigurationSetInput{
		ConfigurationSetName: &s.ConfigurationSet,
		SuppressionOptions:   &types.SuppressionOptions{SuppressedReasons: []types.SuppressionListReason{}},
	})
	if alreadyExists(err) {
		return nil
	}

	return err
}

func (s *Sender) prepareTopic(ctx context.Context, linked bool) (string, error) {
	name := resourceName
	if s.ConfigurationSet != resourceName {
		name += "-" + s.ConfigurationSet
	}

	if linked && !strings.HasSuffix(s.TopicARN, ":"+name) {
		_, err := s.topics.GetTopicAttributes(ctx, &sns.GetTopicAttributesInput{TopicArn: &s.TopicARN})
		if !topicMissing(err) {
			return s.TopicARN, err
		}
	}

	topic, err := s.topics.CreateTopic(ctx, &sns.CreateTopicInput{Name: &name})
	if err != nil {
		return "", err
	}

	topicARN := aws.ToString(topic.TopicArn)
	return topicARN, s.configureTopic(ctx, topicARN)
}

func (s *Sender) configureTopic(ctx context.Context, topicARN string) error {
	policy, err := s.topicPolicy(topicARN)
	if err != nil {
		return err
	}

	for _, attribute := range []struct{ name, value string }{
		{"Policy", policy},
		{"SignatureVersion", "2"},
		{"DeliveryPolicy", deliveryPolicy},
	} {
		_, err := s.topics.SetTopicAttributes(ctx, &sns.SetTopicAttributesInput{
			TopicArn:       &topicARN,
			AttributeName:  &attribute.name,
			AttributeValue: &attribute.value,
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func (s *Sender) topicPolicy(topicARN string) (string, error) {
	topic, err := arn.Parse(topicARN)
	if err != nil {
		return "", err
	}

	configurationSet := arn.ARN{
		Partition: topic.Partition,
		Service:   "ses",
		Region:    topic.Region,
		AccountID: topic.AccountID,
		Resource:  "configuration-set/" + s.ConfigurationSet,
	}
	policy, err := json.Marshal(map[string]any{
		"Version": "2012-10-17",
		"Statement": []any{map[string]any{
			"Effect":    "Allow",
			"Principal": map[string]string{"Service": "ses.amazonaws.com"},
			"Action":    "sns:Publish",
			"Resource":  topicARN,
			"Condition": map[string]any{"StringEquals": map[string]string{
				"AWS:SourceAccount": topic.AccountID,
				"AWS:SourceArn":     configurationSet.String(),
			}},
		}},
	})
	return string(policy), err
}

func (s *Sender) saveTrackingDomain(ctx context.Context, domain string) error {
	options := &sesv2.PutConfigurationSetTrackingOptionsInput{ConfigurationSetName: &s.ConfigurationSet}
	if domain != "" {
		options.CustomRedirectDomain = &domain
		options.HttpsPolicy = types.HttpsPolicyRequire
	}

	_, err := s.client.PutConfigurationSetTrackingOptions(ctx, options)
	return err
}

func (s *Sender) saveDestination(ctx context.Context, current eventSetup, tracking email.Tracking) error {
	destination := &types.EventDestinationDefinition{
		Enabled:            true,
		SnsDestination:     &types.SnsDestination{TopicArn: &s.TopicARN},
		MatchingEventTypes: eventTypes(current.events, tracking),
	}
	name := current.destination
	if name == "" {
		name = resourceName
		_, err := s.client.CreateConfigurationSetEventDestination(ctx, &sesv2.CreateConfigurationSetEventDestinationInput{
			ConfigurationSetName: &s.ConfigurationSet,
			EventDestinationName: &name,
			EventDestination:     destination,
		})
		if !alreadyExists(err) {
			return err
		}
	}

	_, err := s.client.UpdateConfigurationSetEventDestination(ctx, &sesv2.UpdateConfigurationSetEventDestinationInput{
		ConfigurationSetName: &s.ConfigurationSet,
		EventDestinationName: &name,
		EventDestination:     destination,
	})
	return err
}

func eventTypes(current []types.EventType, tracking email.Tracking) []types.EventType {
	events := []types.EventType{
		types.EventTypeDelivery,
		types.EventTypeBounce,
		types.EventTypeComplaint,
		types.EventTypeReject,
		types.EventTypeDeliveryDelay,
	}
	if tracking.Opens {
		events = append(events, types.EventTypeOpen)
	}

	if tracking.Clicks {
		events = append(events, types.EventTypeClick)
	}

	for _, e := range current {
		if e != types.EventTypeOpen && e != types.EventTypeClick && !slices.Contains(events, e) {
			events = append(events, e)
		}
	}

	return events
}

func (s *Sender) Subscribe(ctx context.Context, url string) error {
	_, err := s.topics.Subscribe(ctx, &sns.SubscribeInput{
		TopicArn: &s.TopicARN,
		Protocol: aws.String("https"),
		Endpoint: aws.String(url + Path),
	})
	return err
}

func alreadyExists(err error) bool {
	_, ok := errors.AsType[*types.AlreadyExistsException](err)
	return ok
}

func topicMissing(err error) bool {
	_, ok := errors.AsType[*snstypes.NotFoundException](err)
	return ok
}
