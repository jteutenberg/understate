package planning

import (
	"fmt"

	"github.com/jteutenberg/understate/actions"
	"github.com/jteutenberg/understate/core"
)

// BranchlessPlan plans a partial plan by adding causal links for any open precondition that
// can be fulfilled by the initial state or an existing step, and adding new steps for any
// open precondition that cannot.
// It resolves any threats that have only one option. All other open work remains.
func BranchlessPlan(plan *PartialPlan, actionSet *actions.ActionSet) error {
	var previous *OpenPredicate
	for len(plan.openPreconditions) > 0 {
		// work through them like a queue, pop from front, get them added to the back
		pre := plan.openPreconditions[0]

		if pre == previous {
			return fmt.Errorf("Open precondition cannot be fulfilled: %v", pre.predicate.String())
		}
		previous = pre

		fmt.Println("Processing open precondition: ", pre.predicate.String(), pre.negative, " in step", pre.step.id, "/", len(plan.steps))
		fmt.Println("From: ", pre.step.String())

		// use the initial state if possible
		existing := plan.initialState.Answer(pre.predicate, nil, core.NewQueryContext(), nil)
		exists := false
		for fact := range existing {
			exists = true
			if pre.negative {
				break
			}
			fmt.Println("Adding causal link from initial state to step", pre.step.id, " using fact", fact.String())
			cu := NewCausalLinkUpdate(nil, pre.step, fact, false)
			cu.Apply(plan)
			break
		}
		if exists {
			continue
		}

		if pre.negative {
			fmt.Println("Adding causal link from initial state to step", pre.step.id, " using negative predicate", pre.predicate.String())
			cu := NewCausalLinkUpdate(nil, pre.step, pre.predicate, true)
			cu.Apply(plan)
			continue
		}

		// then look for an effect of existing steps
		for _, step := range plan.steps {
			if !pre.negative {
				for _, effect := range step.positiveEffects {
					if effect.CanUnify(pre.predicate) {
						fmt.Println("Adding causal link from step", step.id, " to step", pre.step.id, " using effect", effect.String())
						fmt.Println("From: ", step.String())
						cu := NewCausalLinkUpdate(step, pre.step, effect, false)
						cu.Apply(plan)
						exists = true
						break
					}
				}
			} else {
				for _, effect := range step.negativeEffects {
					if effect.CanUnify(pre.predicate) {
						fmt.Println("Adding causal link from step", step.id, " to step", pre.step.id, " using effect", effect.String())
						fmt.Println("From: ", step.String())
						cu := NewCausalLinkUpdate(step, pre.step, effect, true)
						cu.Apply(plan)
						exists = true
						break
					}
				}
			}
		}
		if exists {
			continue
		}

		// otherwise create a new step with all viable actions
		var actions []*actions.Action
		var aerr error
		if !pre.negative {
			actions, aerr = actionSet.GetActionsByPositiveEffect(pre.predicate)
			if aerr != nil {
				return aerr
			}
		} else {
			actions, aerr = actionSet.GetActionsByNegativeEffect(pre.predicate)
			if aerr != nil {
				return aerr
			}
		}
		if len(actions) == 0 {
			return fmt.Errorf("No actions found for precondition: %v", pre.predicate.String())
		}
		au := NewAddStepUpdate(actions, pre)
		au.Apply(plan)
	}
	// now look to reduce threats using ordering constraints when there is only one option:
	// 1. threats to causal links from the initial state
	for _, threat := range plan.openThreats {
		if threat.causalLink.fromStep == nil {
			if plan.IsAdjacent(threat.threatStep, threat.causalLink.toStep) {
				continue
			}
			cu := NewOrderingUpdate(threat.causalLink.toStep, threat.threatStep)
			cu.Apply(plan)
		}
	}

	return nil
}
