package domain

import (
	"encoding/json"
	"testing"
)

func TestAccountBookLifecycle(t *testing.T) {
	engine := NewAccountBook()
	if err := engine.OpenTenant(); err != nil {
		t.Fatal(err)
	}
	if err := engine.RegisterAccount(AccountBookRecord{ID: "primary", Quantity: 4, Labels: map[string]string{"zone": "a"}}); err != nil {
		t.Fatal(err)
	}
	if err := engine.LookupAccount("primary", 3); err != nil {
		t.Fatal(err)
	}
	if err := engine.RenameAccount("primary", 2); err != nil {
		t.Fatal(err)
	}
	if got := engine.CountAccounts(); got != 5 {
		t.Fatalf("count = %d; want 5", got)
	}
	if err := engine.CloseTenant(); err != nil {
		t.Fatal(err)
	}
}

func TestAccountBookPrioritiesAndExport(t *testing.T) {
	engine := NewAccountBook()
	_ = engine.RegisterAccount(AccountBookRecord{ID: "low", Quantity: 1})
	_ = engine.RegisterAccount(AccountBookRecord{ID: "high", Quantity: 2})
	if err := engine.PrioritizeAccount("high", 9); err != nil {
		t.Fatal(err)
	}
	values := engine.List()
	if len(values) != 2 || values[0].ID != "high" {
		t.Fatalf("unexpected order: %#v", values)
	}
	values[0].Labels = map[string]string{"changed": "yes"}
	data, err := engine.ExportAccounts()
	if err != nil || !json.Valid(data) {
		t.Fatalf("invalid export: %s, %v", data, err)
	}
}

func TestAccountBookRejectsInvalidOperations(t *testing.T) {
	engine := NewAccountBook()
	if err := engine.RegisterAccount(AccountBookRecord{}); err == nil {
		t.Fatal("expected blank id error")
	}
	if err := engine.RegisterAccount(AccountBookRecord{ID: "one", Quantity: 1}); err != nil {
		t.Fatal(err)
	}
	if err := engine.RegisterAccount(AccountBookRecord{ID: "one"}); err == nil {
		t.Fatal("expected duplicate error")
	}
	if err := engine.RenameAccount("one", 2); err == nil {
		t.Fatal("expected insufficient quantity error")
	}
	if err := engine.PrioritizeAccount("missing", 1); err == nil {
		t.Fatal("expected missing record error")
	}
}
