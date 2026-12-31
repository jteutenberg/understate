package planning

import (
	"strconv"
	"strings"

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
	initialState  state.State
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

	adjacency [][]bool
}

// Step is an abstract action with preconditions and effects that are the
// intersection of a (disjunctive) set of actions
type Step struct {
	id      int
	actions []*actions.Action
	// preconditions shared by all actions in the step
	positivePreconditions []*core.Predicate
	negativePreconditions []*core.Predicate
	// effects shared by all actions in the step
	positiveEffects []*core.Predicate
	negativeEffects []*core.Predicate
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

func NewPartialPlan(initialState state.State, positiveGoals []*core.Predicate, negativeGoals []*core.Predicate) *PartialPlan {
	plan := &PartialPlan{
		initialState:      initialState,
		positiveGoals:     positiveGoals,
		negativeGoals:     negativeGoals,
		steps:             make([]*Step, 0),
		causalLinks:       make([]*CausalLink, 0),
		openPreconditions: make([]*OpenPredicate, 0),
		openThreats:       make([]*ThreatenedLink, 0),
		adjacency:         make([][]bool, 0),
	}

	// add a goal step with no actions, and the goals as preconditions
	goalStep := &Step{
		actions:               make([]*actions.Action, 0),
		positivePreconditions: make([]*core.Predicate, 0),
		negativePreconditions: make([]*core.Predicate, 0),
		positiveEffects:       make([]*core.Predicate, 0),
		negativeEffects:       make([]*core.Predicate, 0),
	}
	for _, goal := range positiveGoals {
		goalStep.positivePreconditions = append(goalStep.positivePreconditions, goal)
	}
	for _, goal := range negativeGoals {
		goalStep.negativePreconditions = append(goalStep.negativePreconditions, goal)
	}
	plan.AddStep(goalStep)

	// all goals are open work
	for _, goal := range positiveGoals {
		plan.openPreconditions = append(plan.openPreconditions, &OpenPredicate{predicate: goal, negative: false, step: goalStep})
	}
	for _, goal := range negativeGoals {
		plan.openPreconditions = append(plan.openPreconditions, &OpenPredicate{predicate: goal, negative: true, step: goalStep})
	}
	return plan
}

func (plan *PartialPlan) AddStep(step *Step) {
	// find a nil slot in the steps list
	found := false
	for i, s := range plan.steps {
		if s == nil {
			found = true
			plan.steps[i] = step
			step.id = i
			break
		}
	}
	if !found {
		plan.steps = append(plan.steps, step)
		step.id = len(plan.steps) - 1
		for i := range plan.adjacency {
			plan.adjacency[i] = append(plan.adjacency[i], false)
		}
		plan.adjacency = append(plan.adjacency, make([]bool, len(plan.steps)))
	}
}

func (plan *PartialPlan) IsAdjacent(step *Step, other *Step) bool {
	return plan.adjacency[step.id][other.id]
}

func (plan *PartialPlan) SetAdjacent(step *Step, other *Step) {
	// total ordering forward
	for i, adj := range plan.adjacency[step.id] {
		plan.adjacency[step.id][i] = adj || plan.adjacency[other.id][i]
	}
	plan.adjacency[step.id][other.id] = true
	// total ordering backward
	for _, stepAdj := range plan.adjacency {
		if stepAdj[step.id] { // this is before step
			stepAdj[other.id] = true // so this is now before other
		}
	}
}

// RemoveOpenPrecondition removes an open precondition from the plan if it is fulfilled by the
// given causal link. This link may or may not be in the plan.
func (plan *PartialPlan) RemoveOpenPrecondition(link *CausalLink) *OpenPredicate {
	for i, openPredicate := range plan.openPreconditions {
		if link.toStep == openPredicate.step && openPredicate.negative == link.isNegative && link.predicate.CanUnify(openPredicate.predicate) {
			plan.openPreconditions = append(plan.openPreconditions[:i], plan.openPreconditions[i+1:]...)
			return openPredicate
		}
	}
	return nil
}

func (step *Step) String() string {
	sb := strings.Builder{}
	sb.WriteString("Step: ")
	sb.WriteString(strconv.Itoa(step.id))
	sb.WriteString(" [")
	for _, action := range step.actions {
		sb.WriteString(action.Signature.String())
		sb.WriteString(", ")
	}
	sb.WriteString("] \n Preconditions: \n  ")
	for _, pre := range step.positivePreconditions {
		sb.WriteString(pre.String())
		sb.WriteString("\n  ")
	}
	for _, pre := range step.negativePreconditions {
		sb.WriteString("  not ")
		sb.WriteString(pre.String())
		sb.WriteString("\n  ")
	}
	sb.WriteString("] \n Effects: \n  ")
	for _, effect := range step.positiveEffects {
		sb.WriteString("  add ")
		sb.WriteString(effect.String())
		sb.WriteString("\n  ")
	}
	for _, effect := range step.negativeEffects {
		sb.WriteString("  del ")
		sb.WriteString(effect.String())
		sb.WriteString("\n  ")
	}
	return sb.String()
}
