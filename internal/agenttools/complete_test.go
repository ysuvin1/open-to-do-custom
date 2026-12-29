package agenttools

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	opsync "github.com/OpenTodoApp/opentodo/internal/sync"
	"github.com/OpenTodoApp/opentodo/internal/webhook"
)

// The completed agent tool set (OpenSpec change agent-tools-complete):
// reminders, project notes, archiving, labels and time entries.

func rome(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Rome")
	if err != nil {
		t.Skip("no tz data")
	}
	return loc
}

func ms(t time.Time) int64 { return t.UnixMilli() }

func firstResult(out map[string]any) map[string]any { return out["results"].([]map[string]any)[0] }

func (f *fixture) opsOn(entity string) int {
	f.t.Helper()
	var n int
	if err := f.sync.DB().QueryRow(`SELECT COUNT(*) FROM ops WHERE entity = ?`, entity).Scan(&n); err != nil {
		f.t.Fatal(err)
	}
	return n
}

func shareWith(f *fixture, pid, role string) {
	f.t.Helper()
	if _, err := f.sync.AddMember(context.Background(), "u1", pid, "u2", role); err != nil {
		f.t.Fatal(err)
	}
}

func TestReminderTools(t *testing.T) {
	f := newFixture(t)
	loc := rome(t)
	f.reg.userZone = func(context.Context, string) *time.Location { return loc }
	c := agent("u1")
	f.task("u1", "block", "Deep work", map[string]any{"due": map[string]any{"date": "2026-10-20", "time": "10:00"}, "deadline": "2026-10-23"})
	f.task("u1", "undated", "Someday", nil)
	ten := ms(time.Date(2026, 10, 20, 10, 0, 0, 0, loc))
	out := f.mustCall(c, "add_reminders", map[string]any{"items": []any{
		map[string]any{"task_id": "block", "kind": "relative", "offset_minutes": 0},
		map[string]any{"task_id": "block", "kind": "relative", "offset_minutes": -30},
		map[string]any{"task_id": "block", "kind": "deadline", "offset_minutes": -1440},
		map[string]any{"task_id": "undated", "kind": "absolute", "at": map[string]any{"date": "2026-11-02", "time": "08:15"}},
		map[string]any{"task_id": "undated", "kind": "absolute", "at": map[string]any{"date": "2026-11-02", "time": "08:15", "tz": "America/New_York"}},
		map[string]any{"task_id": "undated", "kind": "relative"},
	}})
	res := out["results"].([]map[string]any)
	ny, _ := time.LoadLocation("America/New_York")
	want := []int64{ten, ten - 30*60_000, ms(time.Date(2026, 10, 22, 9, 0, 0, 0, loc)), ms(time.Date(2026, 11, 2, 8, 15, 0, 0, loc)), ms(time.Date(2026, 11, 2, 8, 15, 0, 0, ny)), 0}
	for i, w := range want {
		rem := f.entity("u1", "reminder", res[i]["id"].(string))
		var got int64
		_ = json.Unmarshal(rem["fire_at"], &got)
		if got != w {
			t.Fatalf("reminder %d fire_at = %d, want %d (%s)", i, got, w, rem["fire_at"])
		}
	}
	var agentOps int
	_ = f.sync.DB().QueryRow(`SELECT COUNT(*) FROM ops WHERE entity = 'reminder' AND device = 'agent:tok-u1'`).Scan(&agentOps)
	if agentOps == 0 || strings.Contains(firstResult(out)["id"].(string), " ") {
		t.Fatal("reminders not written with the agent device")
	}
	if res[5]["fire_at"] != (*string)(nil) {
		t.Fatalf("undated relative fire_at = %v", res[5]["fire_at"])
	}
	// get_task lists the caller's reminders of the task.
	detail := f.mustCall(c, "get_task", map[string]any{"id": "block"})
	if rs := detail["reminders"].([]reminderOut); len(rs) != 3 {
		t.Fatalf("get_task reminders = %+v", rs)
	}
	// Update the 10:00 one to 09:45; the kind stays.
	id0 := res[0]["id"].(string)
	f.mustCall(c, "update_reminders", map[string]any{"updates": []any{map[string]any{"id": id0, "offset_minutes": -15}}})
	var fire int64
	_ = json.Unmarshal(f.entity("u1", "reminder", id0)["fire_at"], &fire)
	if fire != ten-15*60_000 {
		t.Fatalf("updated fire_at = %d", fire)
	}
	if _, err := f.call(c, "update_reminders", map[string]any{"updates": []any{map[string]any{"id": id0, "at": map[string]any{"date": "2026-11-02", "time": "08:00"}}}}); !isArgErr(err) {
		t.Fatalf("kind change: %v", err)
	}
	// Remove writes a tombstone.
	f.mustCall(c, "remove_reminders", map[string]any{"ids": []string{id0}})
	if !f.entity("u1", "reminder", id0).Deleted() {
		t.Fatal("reminder not removed")
	}
	// The 11th live reminder of a task is refused and nothing is written.
	var items []any
	for i := range 8 {
		items = append(items, map[string]any{"task_id": "block", "kind": "relative", "offset_minutes": -i})
	}
	f.mustCall(c, "add_reminders", map[string]any{"items": items})
	before := f.opsOn("reminder")
	if _, err := f.call(c, "add_reminders", map[string]any{"items": []any{map[string]any{"task_id": "block", "kind": "relative"}}}); toolCode(err) != "invalid" {
		t.Fatalf("11th reminder: %v", err)
	}
	if f.opsOn("reminder") != before {
		t.Fatal("a refused call wrote ops")
	}
	// Bad arguments.
	for _, bad := range []map[string]any{
		{"task_id": "block", "kind": "relative", "offset_minutes": 5},
		{"task_id": "block", "kind": "absolute"},
		{"task_id": "block", "kind": "relative", "at": map[string]any{"date": "2026-11-02", "time": "08:00"}},
		{"task_id": "block", "kind": "absolute", "at": map[string]any{"date": "2026-11-02", "time": "8"}},
		{"task_id": "block", "kind": "soon"},
	} {
		if _, err := f.call(c, "add_reminders", map[string]any{"items": []any{bad}}); !isArgErr(err) {
			t.Fatalf("%v: %v", bad, err)
		}
	}
}

// ios-urgent-alarms: an agent reads and sets a reminder's urgent flag; the flag alone
// moves nothing and keeps the delivery state.
func TestReminderToolsUrgent(t *testing.T) {
	f := newFixture(t)
	c := agent("u1")
	f.task("u1", "flight", "Leave for the airport", map[string]any{"due": map[string]any{"date": "2026-10-20", "time": "06:00"}})
	out := f.mustCall(c, "add_reminders", map[string]any{"items": []any{
		map[string]any{"task_id": "flight", "kind": "relative", "offset_minutes": -30, "urgent": true},
		map[string]any{"task_id": "flight", "kind": "relative", "offset_minutes": -60},
	}})
	res := out["results"].([]map[string]any)
	loud, quiet := res[0]["id"].(string), res[1]["id"].(string)
	if res[0]["urgent"] != true || res[1]["urgent"] != false {
		t.Fatalf("add results = %+v", res)
	}
	if string(f.entity("u1", "reminder", loud)["urgent"]) != "true" {
		t.Fatalf("stored urgent = %s", f.entity("u1", "reminder", loud)["urgent"])
	}
	urgentOf := func() map[string]bool {
		got := map[string]bool{}
		for _, r := range f.mustCall(c, "get_task", map[string]any{"id": "flight"})["reminders"].([]reminderOut) {
			got[r.ID] = r.Urgent
		}
		return got
	}
	if got := urgentOf(); !got[loud] || got[quiet] {
		t.Fatalf("get_task urgent = %v", got)
	}
	before := f.entity("u1", "reminder", quiet)["fire_at"]
	up := f.mustCall(c, "update_reminders", map[string]any{"updates": []any{
		map[string]any{"id": quiet, "urgent": true},
		map[string]any{"id": loud, "urgent": false},
	}})
	if r := up["results"].([]map[string]any); r[0]["status"] != "updated" || r[0]["urgent"] != true || r[1]["urgent"] != false {
		t.Fatalf("update results = %+v", r)
	}
	if got := urgentOf(); got[loud] || !got[quiet] {
		t.Fatalf("after update urgent = %v", got)
	}
	if after := f.entity("u1", "reminder", quiet)["fire_at"]; string(after) != string(before) {
		t.Fatalf("urgent moved the reminder: %s → %s", before, after)
	}
	// Unchanged, and a bad value.
	if r := f.mustCall(c, "update_reminders", map[string]any{"updates": []any{map[string]any{"id": quiet, "urgent": true}}})["results"].([]map[string]any); r[0]["status"] != "unchanged" {
		t.Fatalf("same flag = %+v", r)
	}
	if _, err := f.call(c, "update_reminders", map[string]any{"updates": []any{map[string]any{"id": quiet, "urgent": "yes"}}}); !isArgErr(err) {
		t.Fatalf("urgent yes: %v", err)
	}
	if _, err := f.call(c, "add_reminders", map[string]any{"items": []any{map[string]any{"task_id": "flight", "kind": "relative", "urgent": 1}}}); !isArgErr(err) {
		t.Fatalf("urgent 1: %v", err)
	}
}

// location-reminders: add_reminders supports kind "arrive" with a radius around
// the task's map point (own lat/lon or linked live saved place), get_task
// reports kind and radius_m, and update_reminders still refuses editing them.
func TestReminderToolsArrive(t *testing.T) {
	f := newFixture(t)
	c := agent("u1")
	f.put("u1", "place", "home", map[string]any{"name": "Home", "geo": map[string]any{"lat": 47.3769, "lon": 8.5417}, "position": 1, "created_at": 1})
	f.put("u1", "place", "gone", map[string]any{"name": "Old office", "geo": map[string]any{"lat": 47.37, "lon": 8.54}, "position": 2, "created_at": 1, "deleted_at": 2})
	f.task("u1", "pin", "Buy milk", map[string]any{"location": map[string]any{"name": "Grocer", "lat": 47.3769, "lon": 8.5417}})
	f.task("u1", "at-home", "Water plants", map[string]any{"location": map[string]any{"name": "Home", "place_id": "home"}})
	f.task("u1", "fallback", "Drop off keys", map[string]any{"location": map[string]any{"name": "Old office", "place_id": "gone", "lat": 47.37, "lon": 8.54}})

	out := f.mustCall(c, "add_reminders", map[string]any{"items": []any{
		map[string]any{"task_id": "pin", "kind": "arrive"},
		map[string]any{"task_id": "pin", "kind": "arrive", "radius_m": opsync.MinReminderRadius},
		map[string]any{"task_id": "at-home", "kind": "arrive", "radius_m": opsync.MaxReminderRadius},
		map[string]any{"task_id": "fallback", "kind": "arrive"},
		map[string]any{"task_id": "pin", "kind": "relative"},
	}})
	res := out["results"].([]map[string]any)
	wantRadii := []int{opsync.DefaultReminderRadius, opsync.MinReminderRadius, opsync.MaxReminderRadius, opsync.DefaultReminderRadius}
	for i, wantR := range wantRadii {
		r := res[i]
		if r["kind"] != "arrive" || r["fire_at"] != (*string)(nil) || r["urgent"] != false || r["radius_m"] != wantR {
			t.Fatalf("result %d = %+v, want kind arrive, fire_at nil, urgent false, radius_m %d", i, r, wantR)
		}
		rem := f.entity("u1", "reminder", r["id"].(string))
		if rem.String("kind") != "arrive" || string(rem["offset_minutes"]) != "null" || string(rem["fire_at"]) != "null" || string(rem["radius_m"]) != strconv.Itoa(wantR) {
			t.Fatalf("stored reminder %d = %v", i, rem)
		}
		if _, hasUrgent := rem["urgent"]; hasUrgent {
			t.Fatalf("arrive reminder %d stored urgent: %v", i, rem)
		}
	}
	// Non-arrive reminders keep no radius_m in the result or stored entity.
	if _, has := res[4]["radius_m"]; has {
		t.Fatalf("relative result has radius_m: %+v", res[4])
	}
	if _, has := f.entity("u1", "reminder", res[4]["id"].(string))["radius_m"]; has {
		t.Fatalf("relative reminder stored radius_m")
	}

	// get_task reports kind and radius_m for arrive reminders and nil for time ones.
	gotPin := map[string]reminderOut{}
	for _, r := range f.mustCall(c, "get_task", map[string]any{"id": "pin"})["reminders"].([]reminderOut) {
		gotPin[r.ID] = r
	}
	if len(gotPin) != 3 {
		t.Fatalf("get_task(pin) reminders = %+v", gotPin)
	}
	for i, wantR := range []int{opsync.DefaultReminderRadius, opsync.MinReminderRadius} {
		r := gotPin[res[i]["id"].(string)]
		if r.Kind != "arrive" || r.RadiusM == nil || *r.RadiusM != wantR || r.FireAt != nil || r.OffsetMinutes != nil || r.Urgent {
			t.Fatalf("get_task arrive %d = %+v, want radius %d", i, r, wantR)
		}
	}
	if rel := gotPin[res[4]["id"].(string)]; rel.Kind != "relative" || rel.RadiusM != nil {
		t.Fatalf("get_task relative = %+v", rel)
	}
	homeRs := f.mustCall(c, "get_task", map[string]any{"id": "at-home"})["reminders"].([]reminderOut)
	if len(homeRs) != 1 || homeRs[0].Kind != "arrive" || homeRs[0].RadiusM == nil || *homeRs[0].RadiusM != opsync.MaxReminderRadius {
		t.Fatalf("get_task(at-home) reminders = %+v", homeRs)
	}

	// update_reminders still refuses editing a location reminder and writes nothing.
	arriveID := res[0]["id"].(string)
	before := f.opsOn("reminder")
	if _, err := f.call(c, "update_reminders", map[string]any{"updates": []any{map[string]any{"id": arriveID, "offset_minutes": -10}}}); !isArgErr(err) {
		t.Fatalf("update_reminders on arrive: %v", err)
	}
	if f.opsOn("reminder") != before {
		t.Fatal("refused update_reminders wrote ops")
	}
	// remove_reminders removes it.
	f.mustCall(c, "remove_reminders", map[string]any{"ids": []string{arriveID}})
	if !f.entity("u1", "reminder", arriveID).Deleted() {
		t.Fatal("arrive reminder not removed")
	}
}

// agent-locations: a task whose address the server's search found takes an
// arrive reminder; one whose address was not found is refused until it has a point.
func TestReminderToolsArriveOnFoundAddress(t *testing.T) {
	f := newFixture(t)
	c := agent("u1")
	g := &fakeGeocoder{ok: true, point: GeoPoint{Address: "Via Roma 1, 10121 Torino, Italia", Lat: 45.07, Lon: 7.68}}
	f.reg.SetGeocoder(g)
	loc := map[string]any{"address": "Via Roma 1, 10121 Torino"}
	arrive := func(id string) error {
		_, err := f.call(c, "add_reminders", map[string]any{"items": []any{map[string]any{"task_id": id, "kind": "arrive"}}})
		return err
	}
	id, _ := createWithLocation(f, c, loc)
	if err := arrive(id); err != nil {
		t.Fatalf("arrive on a found address: %v", err)
	}

	g.ok = false
	lost := map[string]any{"address": "Via Milano 2, 10122 Torino"}
	id, _ = createWithLocation(f, c, lost)
	if err := arrive(id); toolCode(err) != "invalid" {
		t.Fatalf("arrive on an address not found: %v", err)
	}
	// The saved location made for it has no point; the one set later is the task's own.
	f.mustCall(c, "update_tasks", map[string]any{"updates": []any{map[string]any{"id": id, "location": map[string]any{"address": lost["address"], "lat": 45.08, "lon": 7.69}}}})
	if err := arrive(id); err != nil {
		t.Fatalf("arrive after the point was set: %v", err)
	}
}

func TestReminderToolsArriveBadInputs(t *testing.T) {
	f := newFixture(t)
	c := agent("u1")
	f.put("u1", "place", "nogeo", map[string]any{"name": "No geo", "geo": nil, "position": 1, "created_at": 1})
	f.put("u1", "place", "gone", map[string]any{"name": "Old office", "geo": map[string]any{"lat": 47.37, "lon": 8.54}, "position": 2, "created_at": 1, "deleted_at": 2})
	f.put("u1", "place", "encplace", map[string]any{"name": fakeSeal("place", "encplace", "name", "Secret"), "geo": fakeSeal("place", "encplace", "geo", `{"lat":47.37,"lon":8.54}`), "position": 3, "created_at": 1})
	f.task("u1", "pin", "Buy milk", map[string]any{"location": map[string]any{"name": "Grocer", "lat": 47.3769, "lon": 8.5417}})
	f.task("u1", "plain", "Call mom", nil)
	f.task("u1", "named", "Visit dentist", map[string]any{"location": map[string]any{"name": "Dentist", "address": "Main St 1"}})
	f.task("u1", "at-nogeo", "Pick up parcel", map[string]any{"location": map[string]any{"name": "No geo", "place_id": "nogeo"}})
	f.task("u1", "at-gone", "Return badge", map[string]any{"location": map[string]any{"name": "Old office", "place_id": "gone"}})
	f.task("u1", "enc", fakeSeal("task", "enc", "title", "Secret"), map[string]any{"location": fakeSeal("task", "enc", "location", `{"name":"Vault","lat":47.37,"lon":8.54}`)})
	f.task("u1", "at-encplace", "Pick up keys", map[string]any{"location": map[string]any{"name": "Secret", "place_id": "encplace"}})

	before := f.opsOn("reminder")
	badArgs := []map[string]any{
		{"task_id": "pin", "kind": "leave"},
		{"task_id": "pin", "kind": "arrive", "radius_m": opsync.MinReminderRadius - 1},
		{"task_id": "pin", "kind": "arrive", "radius_m": 0},
		{"task_id": "pin", "kind": "arrive", "radius_m": -100},
		{"task_id": "pin", "kind": "arrive", "radius_m": opsync.MaxReminderRadius + 1},
		{"task_id": "pin", "kind": "arrive", "radius_m": 150.5},
		{"task_id": "pin", "kind": "arrive", "radius_m": "150"},
		{"task_id": "pin", "kind": "arrive", "radius_m": true},
		{"task_id": "pin", "kind": "relative", "radius_m": 150},
		{"task_id": "pin", "kind": "deadline", "radius_m": 150},
		{"task_id": "pin", "kind": "absolute", "at": map[string]any{"date": "2026-11-02", "time": "08:00"}, "radius_m": 150},
		{"task_id": "pin", "kind": "arrive", "at": map[string]any{"date": "2026-11-02", "time": "08:00"}},
		{"task_id": "pin", "kind": "arrive", "offset_minutes": 0},
		{"task_id": "pin", "kind": "arrive", "offset_minutes": -30},
		{"task_id": "pin", "kind": "arrive", "urgent": true},
		{"task_id": "pin", "kind": "arrive", "urgent": false},
	}
	for _, bad := range badArgs {
		if _, err := f.call(c, "add_reminders", map[string]any{"items": []any{bad}}); !isArgErr(err) {
			t.Fatalf("%v: got %v, want argErr", bad, err)
		}
	}
	// Step past the per-minute write limit window before the remaining refusals.
	f.clock = f.clock.Add(2 * time.Minute)
	for _, id := range []string{"plain", "named", "at-nogeo", "at-gone", "enc", "at-encplace"} {
		_, err := f.call(c, "add_reminders", map[string]any{"items": []any{map[string]any{"task_id": id, "kind": "arrive"}}})
		var te *ToolError
		if toolCode(err) != "invalid" || !asToolErr(err, &te) || te.Data["task_id"] != id || !strings.Contains(te.Message, "update_tasks") {
			t.Fatalf("task %s without point: got %v", id, err)
		}
	}
	encCaller := c
	encCaller.Encrypted = true
	if _, err := f.call(encCaller, "add_reminders", map[string]any{"items": []any{map[string]any{"task_id": "enc", "kind": "arrive"}}}); toolCode(err) != "invalid" {
		t.Fatalf("encrypted caller without readable point: got %v", err)
	}
	// Mixed batch with one valid and one without a point writes nothing.
	if _, err := f.call(c, "add_reminders", map[string]any{"items": []any{
		map[string]any{"task_id": "pin", "kind": "arrive"},
		map[string]any{"task_id": "plain", "kind": "arrive"},
	}}); toolCode(err) != "invalid" {
		t.Fatalf("mixed batch: got %v", err)
	}
	// Unknown task stays not_found.
	if _, err := f.call(c, "add_reminders", map[string]any{"items": []any{map[string]any{"task_id": "nope", "kind": "arrive"}}}); toolCode(err) != "not_found" {
		t.Fatalf("unknown task: got %v", err)
	}
	if f.opsOn("reminder") != before {
		t.Fatalf("bad inputs wrote %d reminder ops", f.opsOn("reminder")-before)
	}
}

func TestReminderToolsArriveIdempotency(t *testing.T) {
	f := newFixture(t)
	c := agent("u1")
	loc := map[string]any{"name": "Grocer", "lat": 47.3769, "lon": 8.5417}
	f.task("u1", "idem", "Buy milk", map[string]any{"location": loc})
	f.task("u1", "race", "Buy bread", map[string]any{"location": loc})
	f.task("u1", "cancel", "Buy fruit", map[string]any{"location": loc})

	// Same client_request_id twice creates one reminder and returns the same id.
	req := map[string]any{
		"items":             []any{map[string]any{"task_id": "idem", "kind": "arrive", "radius_m": 300}},
		"client_request_id": "arrive-idem",
	}
	first := f.mustCall(c, "add_reminders", req)
	opsAfterFirst := f.opsOn("reminder")
	second := f.mustCall(c, "add_reminders", req)
	id1, id2 := firstResult(first)["id"].(string), firstResult(second)["id"].(string)
	if id1 == "" || id1 != id2 {
		t.Fatalf("client_request_id ids = %q and %q", id1, id2)
	}
	if f.opsOn("reminder") != opsAfterFirst {
		t.Fatalf("replay wrote ops: %d → %d", opsAfterFirst, f.opsOn("reminder"))
	}
	if rs := f.mustCall(c, "get_task", map[string]any{"id": "idem"})["reminders"].([]reminderOut); len(rs) != 1 || rs[0].ID != id1 || rs[0].RadiusM == nil || *rs[0].RadiusM != 300 {
		t.Fatalf("replayed reminders = %+v", rs)
	}

	// A replay still answers once the task holds the most reminders.
	var fill []any
	for range MaxRemindersPerTask - 1 {
		fill = append(fill, map[string]any{"task_id": "idem", "kind": "arrive"})
	}
	f.mustCall(c, "add_reminders", map[string]any{"items": fill})
	if again := f.mustCall(c, "add_reminders", req); firstResult(again)["id"] != id1 {
		t.Fatalf("replay on a full task = %v", again)
	}

	// Concurrent calls with the same client_request_id create one reminder.
	const workers = 6
	rawRace, err := json.Marshal(map[string]any{
		"items":             []any{map[string]any{"task_id": "race", "kind": "arrive", "radius_m": 250}},
		"client_request_id": "arrive-race",
	})
	if err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	gotIDs := make([]string, workers)
	errs := make([]error, workers)
	for i := range workers {
		wg.Go(func() {
			<-start
			out, err := f.reg.Call(context.Background(), c, "add_reminders", rawRace)
			if err != nil {
				errs[i] = err
				return
			}
			gotIDs[i] = firstResult(out)["id"].(string)
		})
	}
	close(start)
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("concurrent worker %d: %v", i, err)
		}
		if gotIDs[i] == "" || gotIDs[i] != gotIDs[0] {
			t.Fatalf("concurrent worker %d id = %q, want %q", i, gotIDs[i], gotIDs[0])
		}
	}
	if rs := f.mustCall(c, "get_task", map[string]any{"id": "race"})["reminders"].([]reminderOut); len(rs) != 1 || rs[0].ID != gotIDs[0] || rs[0].RadiusM == nil || *rs[0].RadiusM != 250 {
		t.Fatalf("concurrent reminders = %+v", rs)
	}

	// A cancelled context writes nothing, and retrying with the same request id succeeds.
	rawCancel, err := json.Marshal(map[string]any{
		"items":             []any{map[string]any{"task_id": "cancel", "kind": "arrive", "radius_m": 400}},
		"client_request_id": "arrive-cancel",
	})
	if err != nil {
		t.Fatal(err)
	}
	before := f.opsOn("reminder")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := f.reg.Call(ctx, c, "add_reminders", rawCancel); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled call: got %v, want context.Canceled", err)
	}
	if f.opsOn("reminder") != before {
		t.Fatalf("cancelled call wrote %d reminder ops", f.opsOn("reminder")-before)
	}
	out, err := f.reg.Call(context.Background(), c, "add_reminders", rawCancel)
	if err != nil {
		t.Fatalf("retry after cancel: %v", err)
	}
	id := firstResult(out)["id"].(string)
	if rs := f.mustCall(c, "get_task", map[string]any{"id": "cancel"})["reminders"].([]reminderOut); len(rs) != 1 || rs[0].ID != id || rs[0].Kind != "arrive" || rs[0].RadiusM == nil || *rs[0].RadiusM != 400 {
		t.Fatalf("retried reminders = %+v", rs)
	}
}

func TestRemindersArePersonal(t *testing.T) {
	f := newFixture(t)
	f.put("u1", "project", "p", map[string]any{"name": "Shared", "position": 1, "created_at": 1})
	shareWith(f, "p", opsync.RoleViewer)
	f.task("u1", "t", "Shared task", map[string]any{"project_id": "p", "due": map[string]any{"date": "2026-10-20"}})
	f.put("u1", "reminder", "r-owner", map[string]any{"task_id": "t", "kind": "relative", "offset_minutes": 0, "fire_at": 1, "created_at": 1})
	viewer := agent("u2")
	out := f.mustCall(viewer, "add_reminders", map[string]any{"items": []any{
		map[string]any{"task_id": "t", "kind": "relative", "offset_minutes": 0},
		map[string]any{"task_id": "t", "kind": "relative", "offset_minutes": -10},
	}})
	if out["changed"] != 2 {
		t.Fatalf("viewer add = %v", out)
	}
	if rs := f.mustCall(viewer, "get_task", map[string]any{"id": "t"})["reminders"].([]reminderOut); len(rs) != 2 {
		t.Fatalf("viewer sees %+v", rs)
	}
	if rs := f.mustCall(agent("u1"), "get_task", map[string]any{"id": "t"})["reminders"].([]reminderOut); len(rs) != 1 || rs[0].ID != "r-owner" {
		t.Fatalf("owner sees %+v", rs)
	}
	for name, a := range map[string]map[string]any{
		"update_reminders": {"updates": []any{map[string]any{"id": "r-owner", "offset_minutes": -5}}},
		"remove_reminders": {"ids": []string{"r-owner"}},
	} {
		if _, err := f.call(viewer, name, a); toolCode(err) != "not_found" {
			t.Fatalf("%s on another user's reminder: %v", name, err)
		}
	}
}

func TestRemindersOnExcludedProject(t *testing.T) {
	f := newFixture(t)
	f.reg.exclusions = NewExclusions(f.sync.DB())
	f.put("u1", "project", "private", map[string]any{"name": "Private", "position": 1, "created_at": 1})
	f.task("u1", "t", "Hidden", map[string]any{"project_id": "private"})
	f.put("u1", "reminder", "r1", map[string]any{"task_id": "t", "kind": "absolute", "fire_at": 1, "created_at": 1})
	if err := f.reg.exclusions.Set(context.Background(), "u1", "private", true, nil); err != nil {
		t.Fatal(err)
	}
	c := agent("u1")
	if _, err := f.call(c, "add_reminders", map[string]any{"items": []any{map[string]any{"task_id": "t", "kind": "relative"}}}); toolCode(err) != "not_found" {
		t.Fatalf("add: %v", err)
	}
	if _, err := f.call(c, "remove_reminders", map[string]any{"ids": []string{"r1"}}); toolCode(err) != "not_found" {
		t.Fatalf("remove: %v", err)
	}
	if _, err := f.call(c, "log_time", map[string]any{"items": []any{map[string]any{"task_id": "t", "started_at": "2026-10-12T08:00:00Z", "ended_at": "2026-10-12T08:25:00Z"}}}); toolCode(err) != "not_found" {
		t.Fatalf("log_time: %v", err)
	}
}

func TestProjectNoteTool(t *testing.T) {
	f := newFixture(t)
	c := agent("u1")
	f.put("u1", "project", "client", map[string]any{"name": "Client X", "position": 1, "created_at": 1, "description": "", "notes_doc": ""})
	f.mustCall(c, "update_project", map[string]any{"id": "client", "append_description": "## 2026-10-28\nKick-off."})
	if got := f.entity("u1", "project", "client").String("description"); got != "## 2026-10-28\nKick-off." {
		t.Fatalf("append to empty = %q", got)
	}
	f.mustCall(c, "update_project", map[string]any{"id": "client", "append_description": "## 2026-10-29\nCall notes: budget approved."})
	p := f.entity("u1", "project", "client")
	if got := p.String("description"); got != "## 2026-10-28\nKick-off.\n\n## 2026-10-29\nCall notes: budget approved." {
		t.Fatalf("append = %q", got)
	}
	f.mustCall(c, "update_project", map[string]any{"id": "client", "description": "Budget approved."})
	if got := f.entity("u1", "project", "client").String("description"); got != "Budget approved." {
		t.Fatalf("replace = %q", got)
	}
	var docOps int
	_ = f.sync.DB().QueryRow(`SELECT COUNT(*) FROM ops WHERE field = 'notes_doc' AND device LIKE 'agent:%'`).Scan(&docOps)
	if docOps != 0 {
		t.Fatal("an assistant wrote notes_doc")
	}
	if _, err := f.call(c, "update_project", map[string]any{"id": "client", "description": "a", "append_description": "b"}); !isArgErr(err) {
		t.Fatalf("both: %v", err)
	}
	// Roles: an editor may write the note, a viewer may not.
	f.put("u1", "project", "shared", map[string]any{"name": "Shared", "position": 2, "created_at": 1})
	shareWith(f, "shared", opsync.RoleEditor)
	f.mustCall(agent("u2"), "update_project", map[string]any{"id": "shared", "append_description": "From the editor."})
	if _, err := f.call(agent("u2"), "update_project", map[string]any{"id": "shared", "name": "Renamed"}); toolCode(err) != "forbidden" {
		t.Fatalf("editor rename: %v", err)
	}
	if _, err := f.call(agent("u2"), "archive_projects", map[string]any{"id": "shared", "archived": true}); toolCode(err) != "forbidden" {
		t.Fatalf("editor archive: %v", err)
	}
	if _, err := f.sync.SetMemberRole(context.Background(), "u1", "shared", "u2", opsync.RoleViewer); err != nil {
		t.Fatal(err)
	}
	if _, err := f.call(agent("u2"), "update_project", map[string]any{"id": "shared", "description": "x"}); toolCode(err) != "forbidden" {
		t.Fatalf("viewer note: %v", err)
	}
}

func TestProjectNoteEncrypted(t *testing.T) {
	f := newFixture(t)
	f.put("u1", "project", "p", map[string]any{"name": fakeSeal("project", "p", "name", "Client"), "position": 1, "created_at": 1,
		"description": fakeSeal("project", "p", "description", "First line.")})
	c := agent("u1")
	c.Encrypted = true
	if _, err := f.call(c, "update_project", map[string]any{"id": "p", "append_description": "More."}); toolCode(err) != "encryption_enabled" {
		t.Fatalf("append without a device: %v", err)
	}
	if _, err := f.call(c, "update_project", map[string]any{"id": "p", "append_description": envelope("A")}); toolCode(err) != "encryption_enabled" {
		t.Fatalf("append ciphertext without a device: %v", err)
	}
	if _, err := f.call(c, "update_project", map[string]any{"id": "p", "description": "plain"}); toolCode(err) != "encryption_enabled" {
		t.Fatalf("plain description: %v", err)
	}
	f.mustCall(c, "update_project", map[string]any{"id": "p", "description": envelope("B")})
	// Reminders and archiving carry no content.
	f.task("u1", "t", fakeSeal("task", "t", "title", "Secret"), nil)
	f.mustCall(c, "add_reminders", map[string]any{"items": []any{map[string]any{"task_id": "t", "kind": "absolute", "at": map[string]any{"date": "2026-11-02", "time": "08:00"}}}})
	f.mustCall(c, "start_timer", map[string]any{"task_id": "t"})
	f.mustCall(c, "archive_projects", map[string]any{"id": "p", "archived": true})
	// Through an opted-in device the append is made on the plaintext and sealed there.
	f.put("u1", "project", "q", map[string]any{"name": fakeSeal("project", "q", "name", "Q"), "position": 2, "created_at": 1,
		"description": fakeSeal("project", "q", "description", "First line.")})
	fr := &fakeRelay{}
	c.Relay = fr
	f.mustCall(c, "update_project", map[string]any{"id": "q", "append_description": "Second line."})
	if got := f.entity("u1", "project", "q").String("description"); got != fakeSeal("project", "q", "description", "First line.\n\nSecond line.") {
		t.Fatalf("relayed append stored %q", got)
	}
	var n int
	_ = f.sync.DB().QueryRow(`SELECT COUNT(*) FROM ops WHERE value LIKE '%Second line%'`).Scan(&n)
	if n != 0 {
		t.Fatal("the plaintext reached the op log")
	}
}

func TestArchiveProjects(t *testing.T) {
	f := newFixture(t)
	c := agent("u1")
	f.put("u1", "project", "a", map[string]any{"name": "Client X", "position": 1, "created_at": 1, "archived": false})
	f.put("u1", "project", "b", map[string]any{"name": "Phase 1", "position": 2, "created_at": 1, "archived": false, "parent_id": "a"})
	f.put("u1", "project", "c", map[string]any{"name": "Drafts", "position": 3, "created_at": 1, "archived": false, "parent_id": "b"})
	f.put("u1", "project", "z", map[string]any{"name": "Other", "position": 4, "created_at": 1, "archived": false})
	used := f.reg.limits.dayCount("tok-u1")
	var events []string
	f.sync.SetObserver(func(_ context.Context, changes []opsync.Change) {
		for _, ch := range changes {
			events = append(events, webhook.EventFor(ch))
		}
	})
	out := f.mustCall(c, "archive_projects", map[string]any{"id": "a", "archived": true})
	f.sync.SetObserver(nil)
	if out["changed"] != 3 || f.reg.limits.dayCount("tok-u1")-used != 3 {
		t.Fatalf("archive = %v", out)
	}
	if strings.Join(events, ",") != "project.archived,project.archived,project.archived" {
		t.Fatalf("webhook events = %v, want one project.archived per project", events)
	}
	for _, id := range []string{"a", "b", "c"} {
		if !f.entity("u1", "project", id).Bool("archived") {
			t.Fatalf("%s not archived", id)
		}
	}
	if f.entity("u1", "project", "z").Bool("archived") {
		t.Fatal("an unrelated project was archived")
	}
	var n int
	_ = f.sync.DB().QueryRow(`SELECT COUNT(*) FROM ops WHERE entity = 'project' AND field = 'archived' AND device LIKE 'agent:%'`).Scan(&n)
	if n != 3 {
		t.Fatalf("%d archive ops, want one per project", n)
	}
	f.mustCall(c, "archive_projects", map[string]any{"id": "a", "archived": false})
	if f.entity("u1", "project", "a").Bool("archived") || !f.entity("u1", "project", "b").Bool("archived") {
		t.Fatal("unarchive must bring back the project alone")
	}
	if _, err := f.call(c, "archive_projects", map[string]any{"id": "a"}); !isArgErr(err) {
		t.Fatalf("no archived: %v", err)
	}
	if _, err := f.call(c, "archive_projects", map[string]any{"id": "nope", "archived": true}); toolCode(err) != "not_found" {
		t.Fatalf("unknown: %v", err)
	}
}

func TestUpdateLabels(t *testing.T) {
	f := newFixture(t)
	c := agent("u1")
	f.put("u1", "label", "errand", map[string]any{"name": "errand", "color": "#64748b", "position": 1, "created_at": 1})
	f.put("u1", "label", "home", map[string]any{"name": "home", "color": "#64748b", "position": 2, "created_at": 1})
	f.put("u1", "label", "errands-work", map[string]any{"name": "Errands", "color": "#64748b", "position": 3, "created_at": 1, "workspace_id": "ws-work"})
	for i := range 40 {
		f.task("u1", "t"+string(rune('A'+i/26))+string(rune('a'+i%26)), "Task", map[string]any{"labels": []string{"errand"}})
	}
	before := f.opsOn("task")
	beforeLabel := f.opsOn("label")
	f.mustCall(c, "update_labels", map[string]any{"updates": []any{map[string]any{"id": "errand", "name": "errands"}}})
	if f.opsOn("task") != before || f.opsOn("label") != beforeLabel+1 {
		t.Fatalf("rename wrote %d task ops and %d label ops", f.opsOn("task")-before, f.opsOn("label")-beforeLabel)
	}
	if f.entity("u1", "label", "errand").String("name") != "errands" {
		t.Fatal("not renamed")
	}
	// The name is taken in the default workspace (another workspace's label does not count).
	if _, err := f.call(c, "update_labels", map[string]any{"updates": []any{map[string]any{"id": "home", "name": "Errands"}}}); toolCode(err) != "invalid" {
		t.Fatalf("taken name: %v", err)
	}
	f.mustCall(c, "update_labels", map[string]any{"updates": []any{map[string]any{"id": "home", "color": "#16A34A", "position": 0.5}}})
	if l := f.entity("u1", "label", "home"); l.String("color") != "#16a34a" || l.Number("position") != 0.5 {
		t.Fatalf("recolour = %v", l)
	}
	f.mustCall(c, "update_labels", map[string]any{"updates": []any{map[string]any{"id": "home", "icon": "house"}}})
	if l := f.entity("u1", "label", "home"); l.String("icon") != "house" {
		t.Fatalf("icon = %v", l)
	}
	if _, err := f.call(c, "update_labels", map[string]any{"updates": []any{map[string]any{"id": "home", "icon": "nope"}}}); !isArgErr(err) {
		t.Fatalf("unknown icon: %v", err)
	}
	f.mustCall(c, "update_labels", map[string]any{"updates": []any{map[string]any{"id": "home", "icon": nil}}})
	if l := f.entity("u1", "label", "home"); l.String("icon") != "" {
		t.Fatalf("cleared icon = %v", l)
	}
	if _, err := f.call(c, "update_labels", map[string]any{"updates": []any{map[string]any{"id": "nope", "name": "x"}}}); toolCode(err) != "not_found" {
		t.Fatalf("unknown: %v", err)
	}
}

func TestTimeEntryTools(t *testing.T) {
	f := newFixture(t)
	c := agent("u1")
	f.task("u1", "report", "Write the report", nil)
	f.task("u1", "a", "Task A", nil)
	nine := time.Date(2026, 10, 12, 9, 0, 0, 0, time.UTC)
	out := f.mustCall(c, "log_time", map[string]any{"items": []any{map[string]any{"task_id": "report", "started_at": nine.Format(time.RFC3339), "ended_at": nine.Add(25 * time.Minute).Format(time.RFC3339), "note": "Pomodoro"}}})
	logged := firstResult(out)["id"].(string)
	e := f.entity("u1", "time_entry", logged)
	if e.String("device_id") != "agent:tok-u1" || e.String("user_id") != "u1" || e.Number("ended_at")-e.Number("started_at") != 25*60_000 {
		t.Fatalf("logged entry = %v", e)
	}
	// Invalid ranges are argument errors and write nothing.
	before := f.opsOn("time_entry")
	for _, it := range []map[string]any{
		{"task_id": "report", "started_at": "2026-10-12T09:00:00Z", "ended_at": "2026-10-12T08:00:00Z"},
		{"task_id": "report", "started_at": "2026-10-10T09:00:00Z", "ended_at": "2026-10-11T15:00:00Z"},
		{"task_id": "report", "started_at": "2026-10-12T09:00:00Z", "ended_at": "2026-10-12T11:00:00Z"},
		{"task_id": "report", "started_at": "yesterday", "ended_at": "2026-10-12T09:30:00Z"},
	} {
		if _, err := f.call(c, "log_time", map[string]any{"items": []any{it}}); !isArgErr(err) {
			t.Fatalf("%v: %v", it, err)
		}
	}
	if f.opsOn("time_entry") != before {
		t.Fatal("a refused call wrote ops")
	}
	// The person's timer runs on A: starting B is refused, naming A.
	f.put("u1", "time_entry", "person", map[string]any{"task_id": "a", "user_id": "u1", "started_at": ms(nine.Add(30 * time.Minute)), "ended_at": nil, "device_id": "phone", "note": "", "created_at": 1})
	_, err := f.call(c, "start_timer", map[string]any{"task_id": "report"})
	var te *ToolError
	if toolCode(err) != "timer_running" || !asToolErr(err, &te) || te.Data["task_id"] != "a" {
		t.Fatalf("start while running: %v", err)
	}
	if f.entity("u1", "time_entry", "person")["ended_at"] != nil && string(f.entity("u1", "time_entry", "person")["ended_at"]) != "null" {
		t.Fatal("the person's timer was stopped")
	}
	// Explicit takeover ends A at B's start.
	out = f.mustCall(c, "start_timer", map[string]any{"task_id": "report", "stop_running": true})
	started := firstResult(out)["id"].(string)
	if f.entity("u1", "time_entry", "person").Number("ended_at") != f.entity("u1", "time_entry", started).Number("started_at") {
		t.Fatal("A did not end at B's start")
	}
	// Editing the person's entry is not permitted; the token's own is.
	if _, err := f.call(c, "update_time_entries", map[string]any{"updates": []any{map[string]any{"id": "person", "note": "x"}}}); toolCode(err) != "not_permitted" {
		t.Fatalf("edit person's entry: %v", err)
	}
	f.mustCall(c, "update_time_entries", map[string]any{"updates": []any{map[string]any{"id": logged, "note": "Pomodoro 1", "ended_at": nine.Add(20 * time.Minute).Format(time.RFC3339)}}})
	if e := f.entity("u1", "time_entry", logged); e.String("note") != "Pomodoro 1" || e.Number("ended_at")-e.Number("started_at") != 20*60_000 {
		t.Fatalf("updated = %v", e)
	}
	if _, err := f.call(c, "update_time_entries", map[string]any{"updates": []any{map[string]any{"id": logged, "ended_at": "2026-10-12T08:00:00Z"}}}); !isArgErr(err) {
		t.Fatalf("end before start: %v", err)
	}
	f.mustCall(c, "stop_timer", nil)
	if _, err := f.call(c, "stop_timer", nil); toolCode(err) != "not_found" {
		t.Fatalf("nothing to stop: %v", err)
	}
	// A retried keyed start returns the same entry.
	first := f.mustCall(c, "start_timer", map[string]any{"task_id": "a", "client_request_id": "k1"})
	again := f.mustCall(c, "start_timer", map[string]any{"task_id": "a", "client_request_id": "k1"})
	if firstResult(first)["id"] != firstResult(again)["id"] || firstResult(again)["status"] != "exists" {
		t.Fatalf("replay = %v / %v", first, again)
	}
	// Viewers cannot track.
	f.put("u1", "project", "p", map[string]any{"name": "Shared", "position": 1, "created_at": 1})
	shareWith(f, "p", opsync.RoleViewer)
	f.task("u1", "shared", "Shared", map[string]any{"project_id": "p"})
	if _, err := f.call(agent("u2"), "start_timer", map[string]any{"task_id": "shared"}); toolCode(err) != "forbidden" {
		t.Fatalf("viewer start: %v", err)
	}
	if _, err := f.call(agent("u2"), "log_time", map[string]any{"items": []any{map[string]any{"task_id": "shared", "started_at": "2026-10-12T08:00:00Z", "ended_at": "2026-10-12T08:25:00Z"}}}); toolCode(err) != "forbidden" {
		t.Fatalf("viewer log: %v", err)
	}
}

func asToolErr(err error, te **ToolError) bool {
	e, ok := err.(*ToolError)
	if ok {
		*te = e
	}
	return ok
}

// The new write tools are hidden and refused without write permission.
func TestCompletedToolsNeedWritePermission(t *testing.T) {
	f := newFixture(t)
	f.task("u1", "t", "Task", nil)
	off := agent("u1")
	off.UserAllowsWrites = false
	newTools := []string{"archive_projects", "update_labels", "add_reminders", "update_reminders", "remove_reminders", "start_timer", "stop_timer", "log_time", "update_time_entries"}
	for _, c := range []Caller{off, {UserID: "u1", Scope: "read", OwnerAllowsWrites: true, UserAllowsWrites: true}} {
		listed := map[string]bool{}
		for _, d := range f.reg.Definitions(c) {
			listed[d.Name] = true
		}
		for _, n := range newTools {
			if listed[n] {
				t.Fatalf("%s listed for %+v", n, c)
			}
		}
	}
	if _, err := f.call(off, "start_timer", map[string]any{"task_id": "t"}); toolCode(err) != DeniedByUser {
		t.Fatalf("switched off: %v", err)
	}
	listed := map[string]bool{}
	for _, d := range f.reg.Definitions(agent("u1")) {
		listed[d.Name] = true
	}
	for _, n := range newTools {
		if !listed[n] {
			t.Fatalf("%s not listed for a permitted agent", n)
		}
	}
}

// dayCount is the entities a token changed today (test helper).
func (l *Limiter) dayCount(token string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	if u, ok := l.tokens[token]; ok {
		return u.entities
	}
	return 0
}
