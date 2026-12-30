package mailers_test

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

const topicPrefix = "arn:aws:sns:eu-central-1:000000000000:"

type destination struct {
	Name               string
	Enabled            bool
	MatchingEventTypes []string
	SnsDestination     struct{ TopicArn string }
}

type configurationSet struct {
	SuppressionOptions map[string]any
	TrackingOptions    map[string]any
	destinations       []destination
}

func (s *configurationSet) find(name string) int {
	return slices.IndexFunc(s.destinations, func(d destination) bool { return d.Name == name })
}

type cloud struct {
	sets          map[string]*configurationSet
	topics        map[string]map[string]string
	subscriptions map[string]string
	failing       string
	calls         int
}

type sesRequest struct {
	ConfigurationSetName string
	EventDestinationName string
	CustomRedirectDomain string
	SuppressionOptions   map[string]any
	EventDestination     destination
}

func newCloud(t *testing.T) *cloud {
	t.Helper()
	c := &cloud{
		sets:          map[string]*configurationSet{},
		topics:        map[string]map[string]string{},
		subscriptions: map[string]string{},
	}
	srv := httptest.NewServer(c)
	t.Cleanup(srv.Close)
	t.Setenv("AWS_ENDPOINT_URL", srv.URL)
	return c
}

func (c *cloud) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c.calls++
	_ = r.ParseForm()
	path := strings.Split(strings.TrimPrefix(r.URL.Path, "/v2/email/"), "/")
	action := r.Form.Get("Action")
	if c.failing != "" && (action == c.failing || path[len(path)-1] == c.failing) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, `{"message":"refused"}`)
		return
	}

	if action != "" {
		c.serveSns(w, r, action)
		return
	}

	c.serveSes(w, r, path)
}

func (c *cloud) serveSes(w http.ResponseWriter, r *http.Request, path []string) {
	if path[0] == "account" {
		_, _ = io.WriteString(w, `{
			"ProductionAccessEnabled": true,
			"SendingEnabled": true,
			"SendQuota": {"Max24HourSend": 1000, "SentLast24Hours": 40, "MaxSendRate": 14}
		}`)
		return
	}

	var in sesRequest
	_ = json.NewDecoder(r.Body).Decode(&in)
	if len(path) == 1 {
		if c.sets[in.ConfigurationSetName] != nil {
			refuse(w, "AlreadyExistsException")
			return
		}

		c.sets[in.ConfigurationSetName] = &configurationSet{SuppressionOptions: in.SuppressionOptions}
		_, _ = io.WriteString(w, `{}`)
		return
	}

	set := c.sets[path[1]]
	if set == nil {
		refuse(w, "NotFoundException")
		return
	}

	var out any = struct{}{}
	switch strings.Join(append([]string{r.Method}, path[2:]...), " ") {
	case "GET":
		out = set
	case "GET event-destinations":
		out = map[string]any{"EventDestinations": set.destinations}
	case "PUT tracking-options":
		set.TrackingOptions = map[string]any{"CustomRedirectDomain": in.CustomRedirectDomain}
	case "POST event-destinations":
		if set.find(in.EventDestinationName) >= 0 {
			refuse(w, "AlreadyExistsException")
			return
		}

		in.EventDestination.Name = in.EventDestinationName
		set.destinations = append(set.destinations, in.EventDestination)
	default:
		i := -1
		if len(path) == 4 && r.Method == http.MethodPut {
			i = set.find(path[3])
		}

		if i < 0 {
			refuse(w, "NotFoundException")
			return
		}

		in.EventDestination.Name = path[3]
		set.destinations[i] = in.EventDestination
	}

	_ = json.NewEncoder(w).Encode(out)
}

func refuse(w http.ResponseWriter, kind string) {
	w.Header().Set("X-Amzn-ErrorType", kind)
	w.WriteHeader(http.StatusBadRequest)
	_, _ = fmt.Fprintf(w, `{"message":%q}`, kind)
}

func (c *cloud) serveSns(w http.ResponseWriter, r *http.Request, action string) {
	arn := r.Form.Get("TopicArn")
	if action == "CreateTopic" {
		arn = topicPrefix + r.Form.Get("Name")
		if c.topics[arn] == nil {
			c.topics[arn] = map[string]string{}
		}
	}

	if c.topics[arn] == nil {
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `<ErrorResponse><Error>
			<Type>Sender</Type><Code>NotFound</Code><Message>Topic does not exist</Message>
		</Error></ErrorResponse>`)
		return
	}

	body := ""
	switch action {
	case "CreateTopic":
		body = "<TopicArn>" + arn + "</TopicArn>"
	case "SetTopicAttributes":
		c.topics[arn][r.Form.Get("AttributeName")] = r.Form.Get("AttributeValue")
	case "Subscribe":
		key := subscriptionKey(arn, r.Form.Get("Endpoint"))
		if c.subscriptions[key] == "" {
			c.subscriptions[key] = "PendingConfirmation"
		}
	case "ListSubscriptionsByTopic":
		body = "<Subscriptions>" + c.subscriptionMembers(arn) + "</Subscriptions>"
	}

	_, _ = fmt.Fprintf(w, "<%[1]sResponse><%[1]sResult>%[2]s</%[1]sResult></%[1]sResponse>", action, body)
}

func (c *cloud) subscriptionMembers(topicArn string) string {
	members := ""
	for key, arn := range c.subscriptions {
		topic, url, _ := strings.Cut(key, " ")
		if topic == topicArn {
			members += "<member><Endpoint>" + url + "</Endpoint><SubscriptionArn>" + arn + "</SubscriptionArn></member>"
		}
	}

	return members
}

func subscriptionKey(topicArn, endpoint string) string { return topicArn + " " + endpoint }

func (c *cloud) snapshot(t *testing.T) string {
	t.Helper()
	var sets []any
	for _, name := range slices.Sorted(maps.Keys(c.sets)) {
		sets = append(sets, name, c.sets[name], c.sets[name].destinations)
	}

	b, err := json.Marshal([]any{sets, c.topics, c.subscriptions})
	if err != nil {
		t.Fatal(err)
	}

	return string(b)
}
