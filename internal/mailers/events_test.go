package mailers_test

import (
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/azuradara/notorgo/internal/email"
	"github.com/azuradara/notorgo/internal/mailers"
	"github.com/azuradara/notorgo/internal/ses"
)

const (
	notorgoTopic = topicPrefix + "notorgo"
	newsTopic    = topicPrefix + "news"
	endpoint     = "https://notorgo.acme.test/webhooks/ses"
)

type redirect string

func (region redirect) RoundTrip(r *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"X-Amz-Ses-Region": {string(region)}},
		Body:       http.NoBody,
		Request:    r,
	}, nil
}

type sesFixture struct {
	*mailers.Service
	aws *cloud
}

func setupSes(t *testing.T) sesFixture {
	t.Helper()
	_, s := setup(t)
	http.DefaultClient.Transport = redirect("eu-central-1")
	t.Cleanup(func() { http.DefaultClient.Transport = nil })
	return sesFixture{Service: s, aws: newCloud(t)}
}

func (f sesFixture) add(t *testing.T, name string, config ses.Config) mailers.Mailer {
	t.Helper()
	config.Region = "eu-central-1"
	config.AccessKeyID = "AKIAEXAMPLE"
	m, err := f.Create(t.Context(), mailers.Connection{
		Name:      name,
		Secret:    "lantern",
		PerSecond: new(int32(9)),
		Daily:     new(int32(500)),
		SES:       &config,
	})
	if err != nil {
		t.Fatal(err)
	}

	return m
}

func (f sesFixture) connect(t *testing.T, m mailers.Mailer, tracking email.Tracking) mailers.Mailer {
	t.Helper()
	m, err := f.Track(t.Context(), m.ID, tracking)
	if err != nil {
		t.Fatal(err)
	}

	before := f.aws.snapshot(t)
	again, err := f.Track(t.Context(), m.ID, tracking)
	if after := f.aws.snapshot(t); err != nil || after != before || !reflect.DeepEqual(again.SES, m.SES) {
		t.Fatalf("the second run changed %s to %s, %v", before, after, err)
	}

	return m
}

func (f sesFixture) status(t *testing.T, m mailers.Mailer, events string, tracking email.Tracking) mailers.Status {
	t.Helper()
	got, err := f.Status(t.Context(), m.ID)
	if err != nil || got.Events != events || got.Tracking != tracking {
		t.Fatalf("got %+v %v", got, err)
	}

	return got
}

func TestStatus(t *testing.T) {
	f := setupSes(t)
	got := f.status(t, f.add(t, "SES", ses.Config{}), email.Missing, email.Tracking{})
	if got.PerSecond != 9 || len(got.Quotas) != 2 {
		t.Fatalf("got %+v", got)
	}

	if got.Quotas[0] != (mailers.Quota{Daily: 1000, Sent: 40, Account: true}) || got.Quotas[1].Daily != 500 {
		t.Fatalf("got %+v", got.Quotas)
	}
}

func TestTrackRefusesOtherDomain(t *testing.T) {
	f := setupSes(t)
	m := f.add(t, "SES", ses.Config{})
	http.DefaultClient.Transport = redirect("us-east-1")
	f.aws.calls = 0
	_, err := f.Track(t.Context(), m.ID, email.Tracking{Domain: "links.acme.test"})
	if err == nil || err.Error() != "the tracking domain does not lead to SES in eu-central-1" || f.aws.calls != 0 {
		t.Fatalf("got %v after %d calls", err, f.aws.calls)
	}
}

func TestTrack(t *testing.T) {
	f := setupSes(t)
	first := f.add(t, "SES", ses.Config{})
	tracking := email.Tracking{Opens: true, Domain: "links.acme.test"}
	for _, step := range []string{
		"configuration-sets",
		"CreateTopic",
		"SetTopicAttributes",
		"tracking-options",
		"event-destinations",
		"Subscribe",
	} {
		f.aws.failing = step
		if _, err := f.Track(t.Context(), first.ID, tracking); err == nil {
			t.Fatalf("connected without %s", step)
		}
	}

	f.aws.failing = ""
	first = f.connect(t, first, tracking)
	if first.SES.TopicARN != notorgoTopic || first.SES.ConfigurationSet != "notorgo" {
		t.Fatalf("got %+v", first.SES)
	}

	f.checkSingleSetup(t)
	topic := f.aws.topics[notorgoTopic]
	if !strings.Contains(topic["Policy"], "configuration-set/notorgo") || topic["SignatureVersion"] != "2" {
		t.Fatalf("got %+v", topic)
	}

	if !strings.Contains(topic["DeliveryPolicy"], `"numRetries":12`) {
		t.Fatalf("got %+v", topic)
	}

	if reasons := f.aws.sets["notorgo"].SuppressionOptions["SuppressedReasons"]; fmt.Sprint(reasons) != "[]" {
		t.Fatalf("got %v", reasons)
	}

	f.status(t, first, email.Pending, tracking)
	f.aws.subscriptions[subscriptionKey(notorgoTopic, endpoint)] = notorgoTopic + ":1"
	f.status(t, first, email.Connected, tracking)

	second := f.add(t, "SES 2", ses.Config{})
	f.status(t, second, email.Missing, tracking)
	second = f.connect(t, second, tracking)
	f.status(t, second, email.Connected, tracking)
	f.checkSingleSetup(t)

	f.connect(t, first, email.Tracking{})
	f.status(t, first, email.Connected, email.Tracking{})

	delete(f.aws.topics, notorgoTopic)
	delete(f.aws.subscriptions, subscriptionKey(notorgoTopic, endpoint))
	f.status(t, first, email.Missing, email.Tracking{})
	f.connect(t, first, email.Tracking{})
	f.status(t, first, email.Pending, email.Tracking{})

	_, err := f.Update(t.Context(), first.ID, mailers.Connection{
		Name: "SES",
		SES:  &ses.Config{Region: "eu-west-1", AccessKeyID: "AKIAEXAMPLE", ConfigurationSet: "elsewhere"},
	})
	if err == nil {
		t.Fatal("a missing configuration set was saved")
	}
}

func (f sesFixture) checkSingleSetup(t *testing.T) {
	t.Helper()
	destinations := f.aws.sets["notorgo"].destinations
	if len(f.aws.topics) != 1 || len(f.aws.subscriptions) != 1 || len(destinations) != 1 {
		t.Fatalf("got %s", f.aws.snapshot(t))
	}
}

func TestTrackExistingConfigurationSet(t *testing.T) {
	f := setupSes(t)
	reasons := map[string]any{"SuppressedReasons": []any{"BOUNCE"}}
	other := destination{Name: "other", Enabled: true, MatchingEventTypes: []string{"SEND"}}
	other.SnsDestination.TopicArn = newsTopic
	f.aws.sets["news"] = &configurationSet{
		SuppressionOptions: reasons,
		TrackingOptions:    map[string]any{"CustomRedirectDomain": "go.acme.test"},
		destinations:       []destination{other},
	}
	f.aws.topics[newsTopic] = map[string]string{"Policy": "theirs"}

	news := f.add(t, "News", ses.Config{ConfigurationSet: "news"})
	f.status(t, news, email.Missing, email.Tracking{Domain: "go.acme.test"})
	news = f.connect(t, news, email.Tracking{Clicks: true, Domain: "go.acme.test"})
	if news.SES.TopicARN != topicPrefix+"notorgo-news" || f.aws.topics[newsTopic]["Policy"] != "theirs" {
		t.Fatalf("got %+v in %s", news.SES, f.aws.snapshot(t))
	}

	set := f.aws.sets["news"]
	if !reflect.DeepEqual(set.SuppressionOptions, reasons) {
		t.Fatalf("got %+v", set.SuppressionOptions)
	}

	if len(set.destinations) != 2 || !reflect.DeepEqual(set.destinations[0], other) {
		t.Fatalf("got %+v", set.destinations)
	}

	shared := f.add(t, "Shared", ses.Config{ConfigurationSet: "news", TopicARN: newsTopic})
	shared = f.connect(t, shared, email.Tracking{Opens: true, Domain: "go.acme.test"})
	if shared.SES.TopicARN != newsTopic || f.aws.topics[newsTopic]["Policy"] != "theirs" || len(set.destinations) != 2 {
		t.Fatalf("got %+v in %s", shared.SES, f.aws.snapshot(t))
	}

	types := set.destinations[0].MatchingEventTypes
	if !slices.Contains(types, "SEND") || !slices.Contains(types, "BOUNCE") {
		t.Fatalf("got %v", types)
	}

	delete(f.aws.topics, newsTopic)
	shared = f.connect(t, shared, email.Tracking{Domain: "go.acme.test"})
	if shared.SES.TopicARN != topicPrefix+"notorgo-news" {
		t.Fatalf("got %+v", shared.SES)
	}

	if arn := set.destinations[0].SnsDestination.TopicArn; arn != newsTopic {
		t.Fatalf("got %s", arn)
	}
}
