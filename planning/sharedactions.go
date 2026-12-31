package planning

import (
	"errors"

	"github.com/jteutenberg/understate/actions"
	"github.com/jteutenberg/understate/core"
)

// sharedAction extracts the shared preconditions and effects of a set of actions
// and returns a new step with the shared preconditions and effects
// The shared preconditions and effects are unified with each component action.
func sharedAction(actions []*actions.Action) (*Step, error) {
	if len(actions) == 0 {
		return nil, errors.New("no actions to share")
	}
	step := &Step{
		actions:               actions,
		positivePreconditions: make([]*core.Predicate, 0),
		negativePreconditions: make([]*core.Predicate, 0),
		positiveEffects:       make([]*core.Predicate, 0),
		negativeEffects:       make([]*core.Predicate, 0),
	}
	// initial set is the preconditions of the first action
	for _, pre := range actions[0].PositivePreconditions {
		// check that every other action has an equal (not just unifiable) precondition
		allFound := true
		for _, action := range actions[1:] {
			found := false
			for _, otherPre := range action.PositivePreconditions {
				if pre.Equals(otherPre) {
					found = true
					break
				}
			}
			if !found {
				allFound = false
				break
			}
		}
		if allFound {
			step.positivePreconditions = append(step.positivePreconditions, pre)
		}
		// TODO: we could unify all the Equal preconditions at this point
	}
	for _, pre := range actions[0].NegativePreconditions {
		allFound := true
		for _, action := range actions[1:] {
			found := false
			for _, otherPre := range action.NegativePreconditions {
				if pre.Equals(otherPre) {
					found = true
					break
				}
			}
			if !found {
				allFound = false
				break
			}
		}
		if allFound {
			step.negativePreconditions = append(step.negativePreconditions, pre)
		}
		// TODO: we could unify all the Equal preconditions at this point
	}
	for _, eff := range actions[0].AddEffects {
		allFound := true
		for _, action := range actions[1:] {
			found := false
			for _, otherEff := range action.AddEffects {
				if eff.Equals(otherEff) {
					found = true
					break
				}
			}
			if !found {
				allFound = false
				break
			}
		}
		if allFound {
			step.positiveEffects = append(step.positiveEffects, eff)
		}
	}
	for _, eff := range actions[0].DeleteEffects {
		allFound := true
		for _, action := range actions[1:] {
			found := false
			for _, otherEff := range action.DeleteEffects {
				if eff.Equals(otherEff) {
					found = true
					break
				}
			}
			if !found {
				allFound = false
				break
			}
		}
		if allFound {
			step.negativeEffects = append(step.negativeEffects, eff)
		}
		// TODO: we could unify all the Equal effects at this point
	}
	return step, nil
}
