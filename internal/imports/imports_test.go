package imports_test

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/azuradara/notorgo/internal/contacts"
	"github.com/azuradara/notorgo/internal/db/dbtest"
	"github.com/azuradara/notorgo/internal/images"
	"github.com/azuradara/notorgo/internal/imports"
	"github.com/azuradara/notorgo/internal/segments"
)

type fixture struct {
	*imports.Service
	pool     *pgxpool.Pool
	contacts *contacts.Service
	segments *segments.Service
	stored   map[string]string
}

func setup(t *testing.T) fixture {
	t.Helper()
	pool := dbtest.New(t)
	jobs := dbtest.Jobs(t, pool)
	secretKey := strings.Repeat("x", 32)
	url, stored := store(t)
	imagesSvc, err := images.NewService(pool, secretKey)
	if err != nil {
		t.Fatal(err)
	}

	bucket := images.Bucket{Name: "acme", Region: "us-east-1", Endpoint: url, PathStyle: true, AccessKeyID: "key"}
	if _, err := imagesSvc.SetBucket(t.Context(), images.BucketInput{Bucket: bucket, Secret: "secret"}); err != nil {
		t.Fatal(err)
	}

	clear(stored)
	segmentsSvc := segments.NewService(pool)
	s, err := imports.NewService(pool, jobs, imagesSvc, segmentsSvc, secretKey)
	if err != nil {
		t.Fatal(err)
	}

	return fixture{
		Service:  s,
		pool:     pool,
		contacts: contacts.NewService(pool, jobs),
		segments: segmentsSvc,
		stored:   stored,
	}
}

func store(t *testing.T) (string, map[string]string) {
	t.Helper()
	stored := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPut:
			body, _ := io.ReadAll(r.Body)
			stored[r.URL.Path] = string(body)
		case http.MethodDelete:
			delete(stored, r.URL.Path)
			w.WriteHeader(http.StatusNoContent)
		default:
			body, ok := stored[r.URL.Path]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
			}

			_, _ = io.WriteString(w, body)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL, stored
}

func (f fixture) upload(t *testing.T, content string) imports.Import {
	t.Helper()
	in, err := f.Upload(t.Context(), "people.csv", strings.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}

	return in
}

func (f fixture) work(t *testing.T, id string, attempt int) (imports.Details, error) {
	t.Helper()
	w := &imports.Worker{Service: f.Service}
	workErr := w.Work(t.Context(), &river.Job[imports.Job]{
		JobRow: &rivertype.JobRow{Attempt: attempt, MaxAttempts: 5},
		Args:   imports.Job{ImportID: id},
	})
	details, err := f.Get(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return details, workErr
}

func (f fixture) check(t *testing.T, in imports.Import, segment string, create bool) imports.Details {
	t.Helper()
	if _, err := f.Check(t.Context(), in.ID, options(in, segment, create)); err != nil {
		t.Fatal(err)
	}

	details, err := f.work(t, in.ID, 1)
	if err != nil {
		t.Fatal(err)
	}

	return details
}

func (f fixture) start(t *testing.T, id string) {
	t.Helper()
	if _, err := f.Start(t.Context(), id); err != nil {
		t.Fatal(err)
	}
}

func (f fixture) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := f.pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

func options(in imports.Import, segment string, create bool) imports.Options {
	o := imports.Options{Segment: segment, Create: create}
	for _, c := range in.Columns {
		o.Columns = append(o.Columns, imports.Target{Attribute: c.Attribute, Type: c.Type})
	}

	return o
}

func counts(r imports.Details) string {
	return fmt.Sprintf("%s %d/%d: %d created, %d updated, %d refused", r.Status, r.Done, r.Total, r.Created, r.Updated, r.Refused)
}

const people = `id,Email,Plan,Seats,Trial,_note
ada,ADA@acme.test,pro,3,TRUE,x
bob,,,12,false,
,cleo@acme.test,pro,1,true,

,,,,,
ada,ada@acme.test,free,4,true,
dan,not an email,pro,5,true,
eve,eve@acme.test,pro,6,true,
`

func TestImport(t *testing.T) {
	f := setup(t)
	for _, id := range []string{"ada", "bob", "dan"} {
		saved := contacts.Ref{ID: id, Attributes: map[string]any{"plan": "free", "city": "Rabat"}}
		if _, err := f.contacts.Save(t.Context(), saved); err != nil {
			t.Fatal(err)
		}
	}

	in := f.upload(t, people)
	for key, content := range f.stored {
		if !strings.HasPrefix(key, "/acme/imports/") || strings.Contains(content, "acme.test") {
			t.Errorf("%s is readable in the bucket", key)
		}
	}

	if _, err := f.Start(t.Context(), in.ID); err == nil {
		t.Error("an import was started without a check")
	}

	if got := counts(f.check(t, in, "testers", false)); got != "checked 6/6: 0 created, 2 updated, 4 refused" {
		t.Errorf("without new contacts: got %s", got)
	}

	ada, err := f.contacts.Get(t.Context(), "ada")
	if err != nil || ada.Email != nil {
		t.Errorf("a check changed a contact: %+v %v", ada, err)
	}

	if got := counts(f.check(t, in, "testers", true)); got != "checked 6/6: 1 created, 2 updated, 3 refused" {
		t.Errorf("with new contacts: got %s", got)
	}

	f.start(t, in.ID)
	if _, err := f.Check(t.Context(), in.ID, options(in, "", true)); err == nil {
		t.Error("a running import was checked")
	}

	out, err := f.work(t, in.ID, 1)
	if err != nil {
		t.Fatal(err)
	}

	if got := counts(out); got != "finished 6/6: 1 created, 2 updated, 3 refused" {
		t.Errorf("got %s", got)
	}

	reasons := []imports.Reason{
		{Reason: "invalid email address", Rows: 1},
		{Reason: "the ID is also in an earlier row", Rows: 1},
		{Reason: "the ID is empty", Rows: 1},
	}
	if !slices.Equal(out.Reasons, reasons) {
		t.Errorf("got %+v", out.Reasons)
	}

	ada, err = f.contacts.Get(t.Context(), "ada")
	if err != nil || *ada.Email != "ada@acme.test" || fmt.Sprint(ada.Attributes) != "map[city:Rabat plan:pro seats:3 trial:true]" {
		t.Errorf("got %+v %v", ada, err)
	}

	bob, err := f.contacts.Get(t.Context(), "bob")
	if err != nil || bob.Email != nil || bob.Attributes["plan"] != "free" {
		t.Errorf("an empty cell changed a contact: %+v %v", bob, err)
	}

	testers := segments.Query{Conditions: &segments.Condition{Segment: "testers"}}
	page, err := f.segments.Search(t.Context(), testers, "", 10)
	if err != nil || len(page.Data) != 3 {
		t.Errorf("got %+v %v", page.Data, err)
	}

	_, content, err := f.Refused(t.Context(), in.ID)
	refused := `_row,_reason,id,Email,Plan,Seats,Trial,_note
4,the ID is empty,,cleo@acme.test,pro,1,true,
7,the ID is also in an earlier row,ada,ada@acme.test,free,4,true,
8,invalid email address,dan,not an email,pro,5,true,
`
	if err != nil || string(content) != refused {
		t.Errorf("got %s %v", content, err)
	}
}

func TestResume(t *testing.T) {
	f := setup(t)
	var rows strings.Builder
	rows.WriteString("id,seats\n")
	for i := range 1200 {
		_, _ = fmt.Fprintf(&rows, "usr_%d,%d\n", i, i)
	}

	in := f.upload(t, rows.String()+"usr_3,9\n")
	f.check(t, in, "testers", true)
	f.start(t, in.ID)
	f.exec(t, `CREATE FUNCTION stop() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE 'stopped'; END $$`)
	f.exec(t, `CREATE TRIGGER stop BEFORE INSERT ON contacts FOR EACH ROW
		WHEN (new.external_id = 'usr_700') EXECUTE FUNCTION stop()`)

	out, err := f.work(t, in.ID, 1)
	if got := counts(out); err == nil || got != "importing 500/1201: 500 created, 0 updated, 0 refused" {
		t.Fatalf("got %s %v", got, err)
	}

	f.exec(t, "DROP TRIGGER stop ON contacts")
	out, err = f.work(t, in.ID, 2)
	if got := counts(out); err != nil || got != "finished 1201/1201: 1200 created, 0 updated, 1 refused" || out.Error != nil {
		t.Errorf("got %s %v", got, err)
	}
}

func TestLostFile(t *testing.T) {
	f := setup(t)
	in := f.upload(t, "id\nada\n")
	if _, err := f.Check(t.Context(), in.ID, options(in, "", true)); err != nil {
		t.Fatal(err)
	}

	clear(f.stored)
	if out, err := f.work(t, in.ID, 1); err == nil || out.Status != "checking" || out.Error == nil {
		t.Errorf("first attempt: got %+v %v", out, err)
	}

	if out, err := f.work(t, in.ID, 5); err == nil || out.Status != "failed" || out.Error == nil {
		t.Errorf("last attempt: got %+v %v", out, err)
	}
}

func TestPurge(t *testing.T) {
	f := setup(t)
	old := f.upload(t, "id\nada\n")
	kept := f.upload(t, "id\nbob\n")
	done := f.upload(t, "id\n\"\"\ncleo\n")
	f.check(t, done, "", true)
	f.start(t, done.ID)
	if _, err := f.work(t, done.ID, 1); err != nil {
		t.Fatal(err)
	}

	f.exec(t, `UPDATE imports SET created_at = now() - interval '31 days', finished_at = finished_at - interval '31 days'
		WHERE id <> $1`, kept.ID)

	purger := &imports.Purger{Service: f.Service}
	if err := purger.Work(t.Context(), nil); err != nil {
		t.Fatal(err)
	}

	if _, err := f.Get(t.Context(), old.ID); err == nil {
		t.Error("an old import that was never started is kept")
	}

	out, err := f.Get(t.Context(), done.ID)
	if err != nil || out.HasFile || len(out.Columns) != 0 || out.Created != 1 {
		t.Errorf("got %+v %v", out, err)
	}

	if _, _, err := f.Refused(t.Context(), done.ID); err == nil {
		t.Error("the refused rows of an old import are kept")
	}

	if len(f.stored) != 1 {
		t.Errorf("%d files are kept", len(f.stored))
	}
}

func TestOptions(t *testing.T) {
	f := setup(t)
	isPro := &segments.Condition{Attribute: &segments.Filter{Name: "plan", Operator: "eq", Value: "pro"}}
	if _, err := f.segments.Save(t.Context(), segments.Segment{Name: "pro", Conditions: isPro}); err != nil {
		t.Fatal(err)
	}

	in := f.upload(t, "id,Plan,plan\nada,1,a\n")
	if in.Columns[2].Attribute != "" {
		t.Errorf("two columns have the same attribute: %+v", in.Columns)
	}

	for name, change := range map[string]func(*imports.Options){
		"no ID":                     func(o *imports.Options) { o.Columns[0].Attribute = "name" },
		"the same attribute":        func(o *imports.Options) { o.Columns[2].Attribute = "plan" },
		"another type":              func(o *imports.Options) { o.Columns[2].Type = "number" },
		"a missing column":          func(o *imports.Options) { o.Columns = o.Columns[:2] },
		"a segment with conditions": func(o *imports.Options) { o.Segment = "pro" },
	} {
		o := options(in, "", false)
		change(&o)
		if _, err := f.Check(t.Context(), in.ID, o); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestFormats(t *testing.T) {
	f := setup(t)
	for name, content := range map[string]string{
		"comma":        "id,City\nada,Meknès\n",
		"semicolon":    "\ufeffid;City\r\nada;Meknès\r\n",
		"pipe":         "id|City\nada|Meknès",
		"Windows-1252": "id,City\nada,Mekn\xe8s\n",
		"UTF-16":       encodeUtf16("\ufeffid\tCity\nada\tMeknès\n"),
	} {
		in := f.upload(t, content)
		if in.Total != 1 || len(in.Columns) != 2 {
			t.Errorf("%s: got %+v", name, in)
			continue
		}

		id, city := in.Columns[0], in.Columns[1]
		if id.Attribute != "id" || city.Attribute != "city" || !slices.Equal(city.Samples, []string{"Meknès"}) {
			t.Errorf("%s: got %+v", name, in)
		}
	}
}

func encodeUtf16(s string) string {
	units := utf16.Encode([]rune(s))
	encoded := make([]byte, 0, 2*len(units))
	for _, u := range units {
		encoded = binary.LittleEndian.AppendUint16(encoded, u)
	}

	return string(encoded)
}

func TestDetectedTypes(t *testing.T) {
	f := setup(t)
	in := f.upload(t, "id,phone,code,ratio,big,mixed,المدينة\nada,+212600000000,007,1.5,12345678901234567,1,x\nbob,,1,-2,1,true,y\n")
	var got []string
	for _, c := range in.Columns {
		got = append(got, c.Attribute+":"+c.Type)
	}

	want := []string{"id:text", "phone:text", "code:text", "ratio:number", "big:text", "mixed:text", "المدينة:text"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestUploadRefuses(t *testing.T) {
	f := setup(t)
	for name, content := range map[string]string{
		"empty":         "",
		"only a header": "id,plan\n",
		"a workbook":    "PK\x03\x04\x00\x00",
		"an open quote": "id,plan\nada,\"pro\n",
	} {
		_, err := f.Upload(t.Context(), "people.csv", strings.NewReader(content))
		if err == nil || errors.Is(err, io.EOF) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}
