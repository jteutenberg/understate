package planning

import (
	"github.com/jteutenberg/understate/actions"
	"github.com/jteutenberg/understate/core"
	"github.com/jteutenberg/understate/state"
)

type OpenPredicate struct {
	predicate         *core.Predicate
	negative          bool
	step              *Step
	preconditionIndex int
}

type ThreatenedLink struct {
	causalLink  *CausalLink
	threatStep  *Step
	threatIndex int // index of the effect
}

type PartialPlan struct {
	initialState  *state.State
	positiveGoals []*core.Predicate
	negativeGoals []*core.Predicate
	frame         *core.Frame

	// the plan tracks steps (disjunctions of actions) and causal links between them
	steps       []*Step
	causalLinks []*CausalLink
	// open work can be:
	// any open predicate without a causal link fulfilling it
	// any causal link that is threatened by another predicate
	// any disjunctive set of actions that has at least one unshared precondition with
	//  no causal link fulfilling it
	openPreconditions []*OpenPredicate
	openThreats       []*ThreatenedLink

	// it also has a list of open work, but also completed work giving the decisions made
	// completed work will had an "undo" option. Depending on what was done it could be
	// 1. An ordering between two steps; the causal link that unthreatens
	// 2. A reduction of a disjuntive set; and the set it used to be
	// 3. A predicate and its step; the new causal link that fulfills it
}

// Step is an abstract action with preconditions and effects that are the
// intersection of a (disjunctive) set of actions
type Step struct {
	actions []*actions.Action
	// preconditions shared by all actions in the step
	positivePreconditions []*core.Predicate
	negativePreconditions []*core.Predicate
	// effects shared by all actions in the step
	positiveEffects []*core.Predicate
	negativeEffects []*core.Predicate
	adjacent        []*Step // Steps that come after this one
}

type CausalLink struct {
	fromStep *Step // or nil for a fact in the initial state
	toStep   *Step
	// TODO: is this enough to match the predicate in fromStep to toStep?
	predicate         *core.Predicate
	isNegative        bool
	effectIndex       int
	preconditionIndex int
}

func (step *Step) IsAdjacent(other *Step) bool {
	for _, adjacent := range step.adjacent {
		if adjacent == other {
			return true
		}
	}
	return false
}

func NewPartialPlan(initialState *state.State, positiveGoals []*core.Predicate, negativeGoals []*core.Predicate) *PartialPlan {
	plan := &PartialPlan{
		initialState:      initialState,
		positiveGoals:     positiveGoals,
		negativeGoals:     negativeGoals,
		steps:             make([]*Step, 0),
		causalLinks:       make([]*CausalLink, 0),
		openPreconditions: make([]*OpenPredicate, 0),
		openThreats:       make([]*ThreatenedLink, 0),
	}

	// add a goal step with no actions, and the goals as preconditions
	goalStep := &Step{
		actions:               make([]*actions.Action, 0),
		positivePreconditions: make([]*core.Predicate, 0),
		negativePreconditions: make([]*core.Predicate, 0),
		positiveEffects:       make([]*core.Predicate, 0),
		negativeEffects:       make([]*core.Predicate, 0),
		adjacent:              make([]*Step, 0),
	}
	for _, goal := range positiveGoals {
		goalStep.positivePreconditions = append(goalStep.positivePreconditions, goal)
	}
	for _, goal := range negativeGoals {
		goalStep.negativePreconditions = append(goalStep.negativePreconditions, goal)
	}
	plan.steps = append(plan.steps, goalStep)

	// all goals are open work
	for _, goal := range positiveGoals {
		plan.openPreconditions = append(plan.openPreconditions, &OpenPredicate{predicate: goal, negative: false})
	}
	for _, goal := range negativeGoals {
		plan.openPreconditions = append(plan.openPreconditions, &OpenPredicate{predicate: goal, negative: true})
	}
	return plan
}

func (plan *PartialPlan) AddCausalLink(fromStep *Step, toStep *Step, predicate *core.Predicate, isNegative bool) {
	causalLink := &CausalLink{
		fromStep:          fromStep,
		toStep:            toStep,
		predicate:         predicate,
		effectIndex:       0,
		isNegative:        isNegative,
		preconditionIndex: 0,
	}

	// find the precondition index in toStep
	preconditions := toStep.positivePreconditions
	if isNegative {
		preconditions = toStep.negativePreconditions
	}
	for i, pre := range preconditions {
		if pre.CanUnify(predicate) {
			causalLink.preconditionIndex = i
			break
		}
	}
	// find the effect index in fromStep
	effects := fromStep.positiveEffects
	if isNegative {
		effects = fromStep.negativeEffects
	}
	for i, effect := range effects {
		if effect.CanUnify(predicate) {
			causalLink.effectIndex = i
			break
		}
	}

	plan.causalLinks = append(plan.causalLinks, causalLink)

	// this causal link may be threatened by effects of steps possibly prior to toStep
	for _, step := range plan.steps {
		if toStep.IsAdjacent(step) {
			continue
		}
		effects := step.positiveEffects
		if isNegative {
			effects = step.negativeEffects
		}
		for i, effect := range effects {
			if effect.CanUnify(predicate) {
				plan.openThreats = append(plan.openThreats, &ThreatenedLink{causalLink: causalLink, threatStep: step, threatIndex: i})
			}
		}
	}
}

func (plan *PartialPlan) AddCausalLinkFromInitialState(toStep *Step, predicate *core.Predicate, isNegative bool) {
	causalLink := &CausalLink{
		fromStep:          nil,
		toStep:            toStep,
		predicate:         predicate,
		effectIndex:       0,
		isNegative:        isNegative,
		preconditionIndex: 0,
	}
	plan.causalLinks = append(plan.causalLinks, causalLink)
}

func (plan *PartialPlan) AddStepForPrecondition(actions []*actions.Action, p *OpenPredicate) {
	// find all shared preconditions of the actions
	sharedPreconditions := make([]*core.Predicate, 0)
	// initial set is the preconditions of the first action
	for _, pre := range actions[0].PositivePreconditions {
		sharedPreconditions = append(sharedPreconditions, pre)
	}
	// create a new step with the actions and the shared preconditions
	step := &Step{
		actions:               actions,
		positivePreconditions: sharedPreconditions,
		negativePreconditions: make([]*core.Predicate, 0),
		positiveEffects:       make([]*core.Predicate, 0),
		negativeEffects:       make([]*core.Predicate, 0),
		adjacent:              make([]*Step, 0),
	}

	// this step comes before the step of p and all its adjacent steps
	step.adjacent = append(step.adjacent, p.step)
	for _, adjacent := range p.step.adjacent {
		step.adjacent = append(step.adjacent, adjacent)
	}

	plan.steps = append(plan.steps, step)
	plan.AddCausalLink(step, p.step, p.predicate, p.negative)

	// now add new open work

	// for all shared effects of the new step, causal links to or form any existing step
	// not in its adjacency list might be threatened
	for _, link := range plan.causalLinks {
		if link.fromStep == step || link.toStep.IsAdjacent(p.step) {
			continue
		}
		plan.openThreats = append(plan.openThreats, &ThreatenedLink{causalLink: link, threatStep: link.toStep, threatIndex: link.effectIndex})
	}

	// its shared preconditions are now open work
	for _, pre := range sharedPreconditions {
		plan.openPreconditions = append(plan.openPreconditions, &OpenPredicate{predicate: pre, negative: p.negative, step: step})
	}

	// if it is more than one action and has more than one non-shared precondition or effect,
	// then picking an action is open work
}
