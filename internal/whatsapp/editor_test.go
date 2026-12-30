package whatsapp_test

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/azuradara/notorgo/internal/delivery"
	"github.com/azuradara/notorgo/internal/messages"
	"github.com/azuradara/notorgo/internal/whatsapp"
)

const png = "\x89PNG\r\n\x1a\n"

type editor struct {
	calls    []string
	bodies   []string
	template map[string]any
}

func (e *editor) serve(w http.ResponseWriter, r *http.Request) bool {
	endpoint := r.Method + " " + r.URL.Path
	reply := func(v any) bool {
		_ = json.NewEncoder(w).Encode(v)
		return true
	}
	switch endpoint {
	case "GET /1/message_templates":
		list := []any{}
		if e.template != nil {
			list = append(list, e.template)
		}

		return reply(map[string]any{"data": list})
	case "GET /77":
		return reply(e.template)
	case "GET /example.png":
		_, _ = io.WriteString(w, png)
		return true
	case "POST /5/uploads":
		e.record(r)
		return reply(map[string]string{"id": "upload:9?sig=a"})
	case "POST /upload:9":
		e.record(r)
		return reply(map[string]string{"h": "4::handle"})
	case "DELETE /1/message_templates", "DELETE /2/message_templates":
		e.record(r)
		e.template = nil
		return reply(map[string]bool{"success": true})
	case "POST /1/message_templates", "POST /77":
		e.save(e.record(r))
		return reply(map[string]any{"id": "77", "success": true})
	default:
		return false
	}
}

func (e *editor) record(r *http.Request) []byte {
	body, _ := io.ReadAll(r.Body)
	e.calls = append(e.calls, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery+" "+r.Header.Get("Authorization"))
	e.bodies = append(e.bodies, string(body))
	return body
}

func (e *editor) save(body []byte) {
	var fields map[string]any
	_ = json.Unmarshal(body, &fields)
	if e.template == nil {
		e.template = map[string]any{"id": "77", "rejected_reason": "NONE"}
	}

	maps.Copy(e.template, fields)
	e.template["status"] = "PENDING"
}

func (e *editor) lastCall() string { return e.calls[len(e.calls)-1] }

func (e *editor) lastBody() string { return e.bodies[len(e.bodies)-1] }

func setupEditor(t *testing.T) (fixture, *editor) {
	t.Helper()
	f := setup(t)
	e := &editor{}
	f.meta.editor = e.serve
	return f, e
}

func TestEditor(t *testing.T) {
	f, e := setupEditor(t)
	f.sync(t)

	input := whatsapp.WhatsAppTemplateInput{
		Name:     "receipt",
		Language: "en",
		Header:   &whatsapp.WhatsAppHeader{Type: "text", Text: "Order {{number}}"},
		Body:     "Hi {{name}}, order {{number}} is paid.",
		Footer:   "Acme",
		Buttons: []whatsapp.WhatsAppButton{
			{Type: "reply", Text: "Thanks"},
			{Type: "url", Text: "Open", URL: "https://acme.test/{{1}}"},
			{Type: "phone", Text: "Call", Phone: "+212500000000"},
		},
		Examples: map[string]string{"name": "Ada", "number": "1042"},
	}
	save := func() whatsapp.WhatsAppTemplate {
		t.Helper()
		got, err := f.whatsapp.SaveTemplate(t.Context(), input)
		if err != nil {
			t.Fatal(err)
		}

		return got
	}
	refused := func(want string) {
		t.Helper()
		if _, err := f.whatsapp.SaveTemplate(t.Context(), input); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("got %v, want %q", err, want)
		}
	}

	refused("the example of button_2 is missing")
	input.Examples["button_2"] = "t/1042"
	input.Body = "Hi {{1}}, order {{number}} is paid."
	refused("either names or numbers")
	input.Body = "Hi {{name}}, order {{number}} is paid."
	if len(e.calls) != 0 {
		t.Fatalf("got %v", e.calls)
	}

	input.Buttons[1].URL = "https://acme.test{{1}}"
	refused("is not an address")
	input.Buttons[1].URL = "https://acme.test/{{1}}"
	got := save()
	code := regexp.MustCompile(`"example":\["([a-z2-7]{12})"\]`).FindStringSubmatch(e.bodies[0])[1]
	if w := f.open(http.MethodGet, code, "Mozilla/5.0"); w.Code != http.StatusFound || w.Header().Get("Location") != "https://acme.test/t/1042" {
		t.Fatalf("got %d to %s", w.Code, w.Header().Get("Location"))
	}

	want := `{"category":"UTILITY","components":[` +
		`{"type":"HEADER","format":"TEXT","text":"Order {{number}}",` +
		`"example":{"header_text_named_params":[{"param_name":"number","example":"1042"}]}},` +
		`{"type":"BODY","text":"Hi {{name}}, order {{number}} is paid.",` +
		`"example":{"body_text_named_params":[{"param_name":"name","example":"Ada"},{"param_name":"number","example":"1042"}]}},` +
		`{"type":"FOOTER","text":"Acme"},` +
		`{"type":"BUTTONS","buttons":[` +
		`{"type":"QUICK_REPLY","text":"Thanks"},` +
		`{"type":"URL","text":"Open","url":"https://go.acme.test/l/{{1}}","example":["` + code + `"]},` +
		`{"type":"PHONE_NUMBER","text":"Call","phone_number":"+212500000000"}]}` +
		`],"language":"en","name":"receipt","parameter_format":"NAMED"}`
	if e.bodies[0] != want {
		t.Fatalf("got  %s\nwant %s", e.bodies[0], want)
	}

	gotContent, _ := json.Marshal(got.Content)
	wantContent, _ := json.Marshal(input.WhatsAppContent)
	if string(gotContent) != string(wantContent) {
		t.Fatalf("got  %s\nwant %s", gotContent, wantContent)
	}

	if got.Status != "PENDING" || got.Reason != "" || fmt.Sprint(got.Variables) != "[button_2 name number]" {
		t.Fatalf("got %+v", got)
	}

	input.WhatsAppContent = whatsapp.WhatsAppContent{
		Header:   &whatsapp.WhatsAppHeader{Type: "image"},
		Body:     "Hi {{1}}, it is paid.",
		Examples: map[string]string{"1": "Ada"},
	}
	refused("the example file of the header is missing")
	file, err := f.whatsapp.Upload(t.Context(), false, "a.png", strings.NewReader(png))
	if err != nil || file.Handle != "4::handle" {
		t.Fatalf("got %+v, %v", file, err)
	}

	if e.calls[1] != "POST /5/uploads?file_length=8&file_name=a.png&file_type=image%2Fpng Bearer token" {
		t.Fatalf("got %s", e.calls[1])
	}

	if e.calls[2] != "POST /upload:9?sig=a OAuth token" || e.bodies[2] != png {
		t.Fatalf("got %s with %q", e.calls[2], e.bodies[2])
	}

	if _, err := f.whatsapp.Upload(t.Context(), false, "a.txt", strings.NewReader("text")); err == nil {
		t.Fatal("a text file was uploaded")
	}

	input.Header.Handle = file.Handle
	save()
	want = `{"components":[` +
		`{"type":"HEADER","format":"IMAGE","example":{"header_handle":["4::handle"]}},` +
		`{"type":"BODY","text":"Hi {{1}}, it is paid.","example":{"body_text":[["Ada"]]}}` +
		`],"parameter_format":"POSITIONAL"}`
	if !strings.HasPrefix(e.calls[3], "POST /77?") || e.bodies[3] != want {
		t.Fatalf("got %s %s", e.calls[3], e.bodies[3])
	}

	e.template["status"] = "REJECTED"
	e.template["rejected_reason"] = "PROMOTIONAL"
	review := change("message_template_status_update", `{"event":"REJECTED","message_template_id":77}`)
	f.webhook(t, review, appSecret, http.StatusOK)
	list, err := f.whatsapp.Templates(t.Context())
	if err != nil || len(list) != 1 || list[0].Status != "REJECTED" || list[0].Reason != "PROMOTIONAL" {
		t.Fatalf("got %+v, %v", list, err)
	}

	example := strings.Replace(want, "4::handle", f.metaURL+"/example.png", 1)
	if err := json.Unmarshal([]byte(example), &e.template); err != nil {
		t.Fatal(err)
	}

	f.sync(t)
	input.Header.Handle = ""
	input.Language = "fr"
	save()
	if e.bodies[len(e.bodies)-2] != png || !strings.HasPrefix(e.lastCall(), "POST /1/message_templates") {
		t.Fatalf("got %v", e.calls[4:])
	}

	if err := json.Unmarshal([]byte(example), &e.template); err != nil {
		t.Fatal(err)
	}

	e.template["language"] = "en"
	e.template["category"] = "UTILITY"
	f.sync(t)
	input.Language = "en"
	input.Marketing = true
	save()
	want = strings.Replace(want, "{", `{"category":"MARKETING",`, 1)
	want = strings.Replace(want, `,"parameter_format":"POSITIONAL"`, "", 1)
	if e.bodies[len(e.bodies)-2] != png || e.lastBody() != want {
		t.Fatalf("got %v", e.bodies[4:])
	}

	if err := f.whatsapp.DeleteTemplate(t.Context(), "receipt", "fr"); err == nil {
		t.Fatal("a missing language was deleted")
	}

	if err := f.whatsapp.DeleteTemplate(t.Context(), "receipt", "en"); err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(e.lastCall(), "DELETE /1/message_templates?hsm_id=77&name=receipt ") {
		t.Fatalf("got %v", e.calls)
	}

	if list, err := f.whatsapp.Templates(t.Context()); err != nil || len(list) != 0 {
		t.Fatalf("got %+v, %v", list, err)
	}
}

func TestCategoryChange(t *testing.T) {
	f, e := setupEditor(t)
	run := func(query string) {
		t.Helper()
		if _, err := f.pool.Exec(t.Context(), query); err != nil {
			t.Fatal(err)
		}
	}
	run(`UPDATE whatsapp_numbers SET account_id = '2' WHERE name = '10'`)
	run(`
		INSERT INTO whatsapp_templates (account_id, name, language, category, status, components, id)
		VALUES ('2', 'sale', 'en', 'UTILITY', 'APPROVED', '[{"type":"BODY","text":"Hi"}]', '88')`)
	input := whatsapp.WhatsAppTemplateInput{Name: "sale", Language: "en", Marketing: true, Body: "Hi"}
	_, err := f.whatsapp.SaveTemplate(t.Context(), input)
	if err == nil || !strings.Contains(err.Error(), "already exists in the category utility") || len(e.calls) != 0 {
		t.Fatalf("got %v, %v", err, e.calls)
	}

	run(`UPDATE whatsapp_templates SET status = 'REJECTED' WHERE id = '88'`)
	if _, err := f.whatsapp.SaveTemplate(t.Context(), input); err != nil {
		t.Fatal(err)
	}

	if len(e.calls) != 2 ||
		!strings.HasPrefix(e.calls[0], "POST /1/message_templates") ||
		!strings.HasPrefix(e.calls[1], "DELETE /2/message_templates?hsm_id=88&name=sale ") {
		t.Fatalf("got %v", e.calls)
	}

	list, err := f.whatsapp.Templates(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	list = slices.DeleteFunc(list, func(t whatsapp.WhatsAppTemplate) bool { return t.Name != "sale" })
	if len(list) != 1 || !list[0].Marketing {
		t.Fatalf("got %+v", list)
	}
}

func TestFormButtons(t *testing.T) {
	f, e := setupEditor(t)
	if _, err := f.pool.Exec(t.Context(), `
		INSERT INTO whatsapp_templates (account_id, name, language, category, status, components, id)
		VALUES ('1', 'survey', 'en', 'UTILITY', 'APPROVED', $1, '77')`,
		`[
			{"type": "BODY", "text": "Hi"},
			{"type": "BUTTONS", "buttons": [
				{"type": "QUICK_REPLY", "text": "No"},
				{"type": "FLOW", "text": "Open", "flow_id": 1330019672670511, "flow_action": "DATA_EXCHANGE"}
			]}
		]`,
	); err != nil {
		t.Fatal(err)
	}

	f.send(t, messages.Input{ContactID: "usr_1", Template: "survey"}, delivery.Sent, "")
	want := `{"components":[` +
		`{"index":"1","parameters":[{"action":{"flow_token":"unused"},"type":"action"}],"sub_type":"flow","type":"button"}` +
		`],"language":{"code":"en"},"name":"survey"}`
	if body, _ := json.Marshal(f.meta.sent[0].body["template"]); string(body) != want {
		t.Fatalf("got  %s\nwant %s", body, want)
	}

	list, err := f.whatsapp.Templates(t.Context())
	i := slices.IndexFunc(list, func(t whatsapp.WhatsAppTemplate) bool { return t.Name == "survey" })
	if err != nil || i < 0 || list[i].Problem != "" {
		t.Fatalf("got %+v, %v", list, err)
	}

	input := whatsapp.WhatsAppTemplateInput{Name: "survey", Language: "en", WhatsAppContent: *list[i].Content}
	save := func(want string) {
		t.Helper()
		if _, err := f.whatsapp.SaveTemplate(t.Context(), input); err != nil {
			t.Fatal(err)
		}

		if got := e.lastBody(); !strings.Contains(got, want) {
			t.Fatalf("got  %s\nwant %s", got, want)
		}
	}
	save(`{"type":"FLOW","text":"Open","flow_id":"1330019672670511","flow_action":"data_exchange"}`)
	input.Buttons[1].Form = &whatsapp.WhatsAppForm{ID: "5", Screen: "START"}
	save(`{"type":"FLOW","text":"Open","flow_id":"5","flow_action":"navigate","navigate_screen":"START"}`)
}
