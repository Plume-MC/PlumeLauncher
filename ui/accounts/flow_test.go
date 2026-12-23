package accounts

import (
	"testing"
	"time"

	"errors"
	"plumelauncher/internal/services"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

var errNotFound = errors.New("not found")

type memKeyring map[string]string

func (m memKeyring) Set(k, v string) error { m[k] = v; return nil }
func (m memKeyring) Get(k string) (string, error) {
	v, ok := m[k]
	if !ok {
		return "", errNotFound
	}
	return v, nil
}
func (m memKeyring) Delete(k string) error { delete(m, k); return nil }

func TestAccountSwitchRemoveAddEndToEnd(t *testing.T) {
	root := t.TempDir()
	svc := &services.AccountService{DataRoot: root, Keyring: memKeyring{}}
	// seed via service directly
	if _, err := svc.CreateOffline("mantap"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateOffline("woks"); err != nil {
		t.Fatal(err)
	}
	// ensure first is selected like production files
	list, _ := svc.ListAccounts()
	if len(list) != 2 {
		t.Fatalf("seeded %d", len(list))
	}
	if !list[0].Selected {
		_ = svc.SelectAccount(list[0].UUID)
	}

	a := appmodel.NewApp()
	a.Accounts = svc
	a.SetAccountsCache(list)
	var ctx *ui.Context
	tt := ui.NewTester(func() { ctx = ui.Current(); Dialog(a) }, 1024, 900)
	a.Post = func(fn func()) { ctx.Post(fn) }
	a.OpenAccounts()
	tt.Frame()
	if len(a.Store.Peek().Accounts) != 2 {
		t.Fatalf("store accounts=%d texts=%q", len(a.Store.Peek().Accounts), tt.Texts())
	}

	// Use woks
	if err := tt.Click("Use woks"); err != nil {
		t.Fatalf("click Use: %v", err)
	}
	for i := 0; i < 50; i++ {
		tt.Frame()
		time.Sleep(10 * time.Millisecond)
		if acc := a.ActiveAccount(); acc != nil && acc.Username == "woks" {
			break
		}
	}
	// Queued posts run on the next Tester frame; settle the store updates.
	tt.Advance(time.Second)
	tt.Frame()
	if got := mustList(t, svc); len(got) != 2 {
		t.Fatalf("backend after Use = %d", len(got))
	}
	if a.ActiveAccount() == nil || a.ActiveAccount().Username != "woks" {
		t.Errorf("Use did not switch: active=%v", a.ActiveAccount())
	}
	// The switch list signature includes Selected? It currently does not, so
	// the row badge stays on the old account until rows re-render. Assert
	// the visible bug: two Active badges, or none on woks.
	activeVisible := 0
	for _, txt := range tt.Texts() {
		if txt == "Active" {
			activeVisible++
		}
	}
	if activeVisible != 2 { // hero card + exactly one switch row
		t.Errorf("Use did not re-render rows: visible Active count=%d (want hero + one row = 2) texts=%q", activeVisible, tt.Texts())
	}
	for _, txt := range tt.Texts() {
		_ = txt
	}
	if !tt.HasText("Active") {
		t.Errorf("no Active text")
	}

	// Remove woks (now active, but 2 accounts so allowed)
	if err := tt.Click("Remove woks"); err != nil {
		t.Fatalf("click remove: %v", err)
	}
	tt.Frame()
	if a.AccountsState.Peek().PendingRemove == nil {
		t.Fatalf("pending remove must be set after trash click")
	}
	if err := tt.Click("Remove"); err != nil {
		t.Fatalf("click Remove confirm: %v", err)
	}
	for i := 0; i < 50; i++ {
		tt.Frame()
		time.Sleep(10 * time.Millisecond)
		if len(mustList(t, svc)) == 1 {
			break
		}
	}
	tt.Advance(time.Second)
	tt.Frame()
	if got := mustList(t, svc); len(got) != 1 {
		t.Fatalf("backend after Remove = %d", len(got))
	}
	if len(a.Store.Peek().Accounts) != 1 {
		t.Errorf("Remove did not update list: model=%d", len(a.Store.Peek().Accounts))
	}

	// Add offline baru
	a.OpenAddBand()
	a.SetAccountUsername("baru123")
	tt.Frame()
	if err := tt.Click("Add offline profile"); err != nil {
		t.Fatalf("click add: %v texts=%q", err, tt.Texts())
	}
	for i := 0; i < 50; i++ {
		tt.Frame()
		time.Sleep(10 * time.Millisecond)
		if len(mustList(t, svc)) == 2 {
			break
		}
	}
	tt.Advance(time.Second)
	tt.Frame()
	if got := mustList(t, svc); len(got) != 2 {
		t.Fatalf("backend after Add = %d", len(got))
	}
	if len(a.Store.Peek().Accounts) != 2 {
		t.Errorf("Add did not update list: model=%d", len(a.Store.Peek().Accounts))
	}
}

func mustList(t *testing.T, svc *services.AccountService) []services.Account {
	t.Helper()
	list, err := svc.ListAccounts()
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func TestSkinCapeButtonOpensEditor(t *testing.T) {
	a := appmodel.NewApp()
	a.SetAccountsCache([]services.Account{{UUID: "ms1", Username: "Steve", Type: "microsoft", Selected: true}})
	var ctx *ui.Context
	tt := ui.NewTester(func() { ctx = ui.Current(); Dialog(a) }, 1024, 900)
	a.Post = func(fn func()) { ctx.Post(fn) }
	a.OpenAccounts()
	tt.Frame()
	if err := tt.Click("Skin & Cape"); err != nil {
		t.Fatalf("skin button not clickable: %v texts=%q", err, tt.Texts())
	}
	if !a.SkinOpen.Peek() {
		t.Fatal("skin dialog must open")
	}
	if a.AccountsOpen.Peek() {
		t.Fatal("accounts dialog must close when skin editor opens")
	}
}
