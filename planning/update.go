package planning

import (
	"fmt"

	"github.com/jteutenberg/understate/actions"
	"github.com/jteutenberg/understate/core"
)

type Update interface {
	Apply(plan *PartialPlan)
	Undo(plan *PartialPlan)
}

type OrderingUpdate struct {
	from              *Step
	to                *Step
	historicAdjacency [][]bool
}

type CausalLinkUpdate struct {
	fromStep          *Step
	toStep            *Step
	predicate         *core.Predicate
	isNegative        bool
	effectIndex       int
	preconditionIndex int
	threats           []*ThreatenedLink // any new threats
	work              *OpenPredicate    // any work completed
}

type AddStepUpdate struct {
	actions          []*actions.Action
	p                *OpenPredicate
	step             *Step
	orderingUpdate   *OrderingUpdate
	causalLinkUpdate *CausalLinkUpdate
}

func NewOrderingUpdate(fromStep *Step, toStep *Step) *OrderingUpdate {
	u := &OrderingUpdate{
		from: fromStep,
		to:   toStep,
	}
	return u
}

func (u *OrderingUpdate) Apply(plan *PartialPlan) {
	// store old history
	u.historicAdjacency = make([][]bool, len(plan.steps))
	for i := range plan.steps {
		if plan.adjacency[i] != nil {
			u.historicAdjacency[i] = make([]bool, len(plan.steps))
			copy(u.historicAdjacency[i], plan.adjacency[i])
		}
	}
	plan.SetAdjacent(u.from, u.to)
	// TODO: clear any relevant threats, keep track for undo
}

func (u *OrderingUpdate) Undo(plan *PartialPlan) {
	// replace any non-nil adjacency
	for i, adjacency := range plan.adjacency {
		if adjacency != nil {
			copy(adjacency, u.historicAdjacency[i])
		}
	}
}

func NewCausalLinkUpdate(fromStep *Step, toStep *Step, predicate *core.Predicate, isNegative bool) *CausalLinkUpdate {
	u := &CausalLinkUpdate{
		fromStep:   fromStep,
		toStep:     toStep,
		predicate:  predicate,
		isNegative: isNegative,
	}
	// find the precondition index in toStep
	preconditions := toStep.positivePreconditions
	if isNegative {
		preconditions = toStep.negativePreconditions
	}
	for i, pre := range preconditions {
		if pre.CanUnify(predicate) {
			u.preconditionIndex = i
			break
		}
	}

	if fromStep == nil {
		// this is a causal link from the initial state
		return u
	}
	// find the effect index in fromStep
	effects := fromStep.positiveEffects
	if isNegative {
		effects = fromStep.negativeEffects
	}
	for i, effect := range effects {
		if effect.CanUnify(predicate) {
			u.effectIndex = i
			break
		}
	}
	return u
}

func (u *CausalLinkUpdate) Apply(plan *PartialPlan) {
	causalLink := &CausalLink{
		fromStep:          u.fromStep,
		toStep:            u.toStep,
		predicate:         u.predicate,
		effectIndex:       u.effectIndex,
		isNegative:        u.isNegative,
		preconditionIndex: u.preconditionIndex,
	}
	plan.causalLinks = append(plan.causalLinks, causalLink)

	u.threats = make([]*ThreatenedLink, 0)
	// can be threatened by effects of steps not after toStep and not prior to fromStep
	for _, step := range plan.steps {
		if plan.IsAdjacent(u.toStep, step) || (u.fromStep != nil && plan.IsAdjacent(step, u.fromStep)) {
			continue
		}
		effects := step.positiveEffects
		if u.isNegative {
			effects = step.negativeEffects
		}
		for i, effect := range effects {
			if effect.CanUnify(u.predicate) {
				u.threats = append(u.threats, &ThreatenedLink{causalLink: causalLink, threatStep: step, threatIndex: i})
			}
		}
	}
	plan.openThreats = append(plan.openThreats, u.threats...)

	u.work = plan.RemoveOpenPrecondition(causalLink)
}

func (u *CausalLinkUpdate) Undo(plan *PartialPlan) {
	// relies on all additional threats to be at the end of the list
	// TODO: should we be more reliable and use sets?
	plan.openThreats = plan.openThreats[:len(plan.openThreats)-len(u.threats)]
	plan.causalLinks = plan.causalLinks[:len(plan.causalLinks)-1]
	if u.work != nil {
		plan.openPreconditions = append(plan.openPreconditions, u.work)
	}
}

func NewAddStepUpdate(actions []*actions.Action, p *OpenPredicate) *AddStepUpdate {
	u := &AddStepUpdate{
		actions: actions,
		p:       p,
	}
	return u
}

func (u *AddStepUpdate) Apply(plan *PartialPlan) {
	if len(u.actions) > 1 {
		var err error
		u.step, err = sharedAction(u.actions)
		if err != nil {
			panic(err)
		}
	} else {
		u.step = &Step{
			actions:               u.actions,
			positivePreconditions: u.actions[0].PositivePreconditions,
			negativePreconditions: u.actions[0].NegativePreconditions,
			positiveEffects:       u.actions[0].AddEffects,
			negativeEffects:       u.actions[0].DeleteEffects,
		}
	}
	plan.AddStep(u.step)

	fmt.Println("Added step: ", u.step.id, "/", len(plan.steps))
	fmt.Println(" Step: ", u.step.String())
	//for _, action := range u.step.actions {
	//	fmt.Println(" Action: ", action.Signature.String())
	//}

	orderingUpdate := NewOrderingUpdate(u.step, u.p.step)
	orderingUpdate.Apply(plan)
	u.orderingUpdate = orderingUpdate

	causalLinkUpdate := NewCausalLinkUpdate(u.step, u.p.step, u.p.predicate, u.p.negative)
	causalLinkUpdate.Apply(plan)
	u.causalLinkUpdate = causalLinkUpdate

	// its shared preconditions are now open work
	for _, pre := range u.step.positivePreconditions {
		plan.openPreconditions = append(plan.openPreconditions, &OpenPredicate{predicate: pre, negative: false, step: u.step})
	}
	for _, pre := range u.step.negativePreconditions {
		plan.openPreconditions = append(plan.openPreconditions, &OpenPredicate{predicate: pre, negative: true, step: u.step})
	}

	// if it is more than one action and has more than one non-shared precondition or effect,
	// then picking an action is open work
	if len(u.actions) > 1 {
		// TODO: a pick action open work in the plan
	}
}

func (u *AddStepUpdate) Undo(plan *PartialPlan) {
	u.causalLinkUpdate.Undo(plan)
	u.orderingUpdate.Undo(plan)
	plan.steps = plan.steps[:len(plan.steps)-1]
	// remove any open work for this step
	newOpenPreconditions := make([]*OpenPredicate, 0)
	for _, openPredicate := range plan.openPreconditions {
		if openPredicate.step != u.step {
			newOpenPreconditions = append(newOpenPreconditions, openPredicate)
		}
	}
	plan.openPreconditions = newOpenPreconditions
}
