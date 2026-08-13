package batch

import (
	"testing"

	"example.com/accountlookup/model"
)

func TestApplyOperations(t *testing.T) {
	current := []model.Account{{ID: "one", Name: "One"}, {ID: "two", Name: "Two"}}
	result, err := Apply(current, []Operation{
		{Kind: Upsert, Value: model.Account{ID: "one", Name: "Updated"}},
		{Kind: Delete, ID: "two"},
		{Kind: Upsert, Value: model.Account{ID: "three", Name: "Three"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Created != 1 || result.Updated != 1 || result.Deleted != 1 || len(result.Values) != 2 {
		t.Fatalf("unexpected result: %#v", result)
	}
	if current[0].Name != "One" {
		t.Fatal("Apply mutated input")
	}
}

func TestApplyFailureReturnsNoPartialResult(t *testing.T) {
	result, err := Apply([]model.Account{{ID: "one", Name: "One"}}, []Operation{
		{Kind: Upsert, Value: model.Account{ID: "two", Name: "Two"}},
		{Kind: Delete, ID: "missing"},
	})
	if err == nil {
		t.Fatal("expected operation error")
	}
	if len(result.Values) != 0 || result.Created != 0 {
		t.Fatalf("partial result leaked: %#v", result)
	}
	if err := ValidateUnique([]model.Account{{ID: "x"}, {ID: "x"}}); err == nil {
		t.Fatal("expected duplicate error")
	}
}
