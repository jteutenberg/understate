package actions

import (
	"github.com/jteutenberg/understate/core"
)

type ActionSet struct {
	actions                       []*Action
	actionsByPositiveEffect       map[string][]*Action
	actionsByNegativeEffect       map[string][]*Action
	actionsByPositivePrecondition map[string][]*Action
}

func NewActionSet() *ActionSet {
	return &ActionSet{
		actions:                       make([]*Action, 0),
		actionsByPositiveEffect:       make(map[string][]*Action),
		actionsByNegativeEffect:       make(map[string][]*Action),
		actionsByPositivePrecondition: make(map[string][]*Action),
	}
}

func (as *ActionSet) AddAction(action *Action) {
	as.actions = append(as.actions, action)
	for _, effect := range action.AddEffects {
		label := effect.Definition.Functor
		if as.actionsByPositiveEffect[label] == nil {
			as.actionsByPositiveEffect[label] = make([]*Action, 0)
		}
		as.actionsByPositiveEffect[label] = append(as.actionsByPositiveEffect[label], action)
	}
	for _, effect := range action.DeleteEffects {
		label := effect.Definition.Functor
		if as.actionsByNegativeEffect[label] == nil {
			as.actionsByNegativeEffect[label] = make([]*Action, 0)
		}
		as.actionsByNegativeEffect[label] = append(as.actionsByNegativeEffect[label], action)
	}
	for _, precondition := range action.PositivePreconditions {
		label := precondition.Definition.Functor
		if as.actionsByPositivePrecondition[label] == nil {
			as.actionsByPositivePrecondition[label] = make([]*Action, 0)
		}
		as.actionsByPositivePrecondition[label] = append(as.actionsByPositivePrecondition[label], action)
	}
}

// Gets a partially or fully ground action after unifying
// the action signature with the given Predicate
func (as *ActionSet) GetAction(signature *core.Predicate) (*Action, error) {
	for _, action := range as.actions {
		if action.Signature.CanUnify(signature) {
			act, err := action.Clone()
			if err != nil {
				return nil, err
			}
			act.Signature.Unify(signature)
			return act, nil
		}
	}
	return nil, nil
}

// ApplicableActions finds all valid unifications with each action's signature.
func (as *ActionSet) ApplicableActions(answerer core.Answerer, ctx core.QueryContext) <-chan *Action {
	output := make(chan *Action)
	go func() {
		defer close(output)
		for _, action := range as.actions {
			if ctx.Err() != nil {
				return
			}
			groundActions := action.GetApplicableActions(answerer, ctx)
			for groundAction := range groundActions {
				output <- groundAction
			}
		}
	}()
	return output
}

// Gets gound actions after unifying one matching effect with the given Predicate
func (as *ActionSet) GetActionsByPositiveEffect(effect *core.Predicate) ([]*Action, error) {
	label := effect.Definition.Functor
	results := make([]*Action, 0)
	for _, action := range as.actionsByPositiveEffect[label] {
		for i, posEffect := range action.AddEffects {
			if posEffect.CanUnify(effect) {
				act, err := action.Clone()
				if err != nil {
					return nil, err
				}
				act.AddEffects[i].Unify(effect)
				results = append(results, act)
			}
		}
	}
	return results, nil
}

// Gets gound actions after unifying one matching effect with the given Predicate
func (as *ActionSet) GetActionsByNegativeEffect(effect *core.Predicate) ([]*Action, error) {
	label := effect.Definition.Functor
	results := make([]*Action, 0)
	for _, action := range as.actionsByNegativeEffect[label] {
		for i, negEffect := range action.DeleteEffects {
			if negEffect.CanUnify(effect) {
				act, err := action.Clone()
				if err != nil {
					return nil, err
				}
				act.DeleteEffects[i].Unify(effect)
				results = append(results, act)
			}
		}
	}
	return results, nil
}

// Gets gound actions after unifying one matching precondition with the given Predicate
func (as *ActionSet) GetActionsByPositivePrecondition(precondition *core.Predicate) []*Action {
	label := precondition.Definition.Functor
	results := make([]*Action, 0)
	for _, action := range as.actionsByPositivePrecondition[label] {
		if precondition.CanUnify(action.Signature) {
			results = append(results, action)
		}
	}
	return results
}
