package core

import (
	"errors"
	"testing"

	"github.com/jteutenberg/bitset-go"
)

func TestQueryContextFail(t *testing.T) {
	ctx := NewQueryContext()
	if ctx.Err() != nil {
		t.Fatalf("fresh context has err %v", ctx.Err())
	}
	first := errors.New("boom")
	ctx.Fail(first)
	select {
	case <-ctx.Done():
	default:
		t.Fatal("expected Done after Fail")
	}
	if ctx.Err() != first {
		t.Fatalf("err: %v", ctx.Err())
	}
	ctx.Fail(errors.New("other"))
	if ctx.Err() != first {
		t.Fatalf("first err should stick: %v", ctx.Err())
	}
	ctx.Cancel()
	if ctx.Err() != first {
		t.Fatalf("Cancel should not clear err: %v", ctx.Err())
	}
}

func TestSimpleUnify(t *testing.T) {
	cow := Atomic{Index: 1, Value: "cow"}
	grass := Atomic{Index: 2, Value: "grass"}
	plantType := Type{
		Name:    "Plant",
		Atomics: bitset.NewIntSetFromUInts([]uint{grass.Index}),
	}
	herbivoreType := Type{
		Name:    "Herbivore",
		Atomics: bitset.NewIntSetFromUInts([]uint{cow.Index}),
	}
	def := &PredicateDefinition{
		Functor: "eat",
		ArgDefinitions: []ArgumentDefinition{
			{Label: "Eater", Type: &herbivoreType},
			{Label: "Food", Type: &plantType},
		},
	}

	predA := &Predicate{
		Definition: def,
		VarRefs: []*VariableReference{
			{Label: "X", Ref: &cow},
			{Label: "Y", Ref: nil},
		},
	}
	predB := &Predicate{
		Definition: def,
		VarRefs: []*VariableReference{
			{Label: "A", Ref: nil},
			{Label: "B", Ref: &grass},
		},
	}
	if !predA.CanUnify(predB) {
		t.Errorf("predicates cannot unify")
	}
	err := predA.Unify(predB)
	if err != nil {
		t.Errorf("error unifying predicates: %v", err)
	}
	if predA.String() != "eat(cow, grass)" {
		t.Errorf("unified predicate: %v", predA)
	}
}

func TestCloneVars(t *testing.T) {
	def := &PredicateDefinition{
		Functor: "eat",
		ArgDefinitions: []ArgumentDefinition{
			{Label: "Eater", Type: nil},
			{Label: "Food", Type: nil},
		},
	}
	pred := &Predicate{
		Definition: def,
		VarRefs: []*VariableReference{
			{Label: "X", Ref: nil},
			{Label: "Y", Ref: nil},
		},
	}
	pred.VarRefs[1].Ref = pred.VarRefs[0]
	clonedU, err := pred.Clone()
	if err != nil {
		t.Fatal(err)
	}
	cloned := clonedU.(*Predicate)
	if cloned.VarRefs[1].Dereference() != cloned.VarRefs[0].Dereference() {
		t.Errorf("cloning did not preserve shared variable")
	}
	if cloned.String() != "eat(X, X)" {
		t.Errorf("cloned predicate: %v", cloned)
	}
}

func TestCloneAtomic(t *testing.T) {
	def := &PredicateDefinition{
		Functor: "eat",
		ArgDefinitions: []ArgumentDefinition{
			{Label: "Eater", Type: nil},
			{Label: "Food", Type: nil},
		},
	}
	rat := &Atomic{Index: 1, Value: "rat"}
	pred := &Predicate{
		Definition: def,
		VarRefs: []*VariableReference{
			{Label: "X", Ref: rat},
			{Label: "Y", Ref: nil},
		},
	}
	pred.VarRefs[1].Ref = pred.VarRefs[0]
	clonedU, err := pred.Clone()
	if err != nil {
		t.Fatal(err)
	}
	cloned := clonedU.(*Predicate)
	if cloned.VarRefs[1].Dereference() != cloned.VarRefs[0].Dereference() {
		t.Errorf("cloning did not preserve structure")
	}
	if cloned.String() != "eat(rat, rat)" {
		t.Errorf("cloned predicate: %v", cloned)
	}
}
