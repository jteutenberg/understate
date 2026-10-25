package actions

import (
	"github.com/jteutenberg/understate/core"
	"github.com/jteutenberg/understate/state"
)

type Action struct {
	Signature             *core.Predicate
	allPreconditions      []*core.Predicate
	PositivePreconditions []*core.Predicate
	NegativePreconditions []*core.Predicate
	AddEffects            []*core.Predicate
	DeleteEffects         []*core.Predicate
	frame                 *core.Frame
}

func NewAction(signature *core.Predicate, preconditions []*core.Predicate, effects []*core.Predicate, frame *core.Frame) *Action {

	// any not() preconditions can be split off into a negative precondition set
	positivePreconditions := make([]*core.Predicate, 0, len(preconditions))
	negativePreconditions := make([]*core.Predicate, 0, len(preconditions))
	for _, precond := range preconditions {
		if precond.Definition.Functor == "not" {
			negativePreconditions = append(negativePreconditions, precond.VarRefs[0].Ref.(*core.Predicate))
		} else {
			positivePreconditions = append(positivePreconditions, precond)
		}
	}
	// and effects
	addEffects := make([]*core.Predicate, 0, len(effects))
	deleteEffects := make([]*core.Predicate, 0, len(effects))
	for _, effect := range effects {
		if effect.Definition.Functor == "not" {
			deleteEffects = append(deleteEffects, effect.VarRefs[0].Ref.(*core.Predicate))
		} else {
			addEffects = append(addEffects, effect)
		}
	}
	return &Action{
		Signature:             signature,
		allPreconditions:      preconditions,
		PositivePreconditions: positivePreconditions,
		NegativePreconditions: negativePreconditions,
		AddEffects:            addEffects,
		DeleteEffects:         deleteEffects,
		frame:                 frame,
	}
}

// Applicable when all preconditions are met according to the given answerer
func (a *Action) IsApplicable(ans core.Answerer) (bool, error) {
	// test the conjunction of all preconditions
	if len(a.allPreconditions) > 0 {
		ctx := core.NewQueryContext()
		answers := core.AnswerConjunction(ans, a.allPreconditions, a.frame, ctx, core.NewSearchHistory())
		answer := <-answers
		if err := ctx.Err(); err != nil {
			return false, err
		}
		if answer == nil {
			return false, nil
		}
	}
	return true, nil
}

// Return ground versions of this action that are applicable to the given answerer
func (a *Action) GetApplicableActions(ans core.Answerer, ctx core.QueryContext) <-chan *Action {
	output := make(chan *Action)
	go func() {
		defer close(output)
		answers := core.AnswerConjunction(ans, a.allPreconditions, a.frame, ctx, core.NewSearchHistory())
		for answer := range answers {
			if answer == nil {
				continue
			}
			groundAction, err := a.Clone()
			if err != nil {
				ctx.Fail(err)
				return
			}
			// unify all preconditions
			for i, precond := range groundAction.allPreconditions {
				precond.Unify(answer[i])
			}
			output <- groundAction
		}
	}()
	return output
}

// ApplyTo updates any ground effects of this action to the given state
func (a *Action) ApplyTo(s state.State) {
	for _, addEffect := range a.AddEffects {
		if addEffect.IsFact() {
			s.SetTrue(addEffect)
		}
	}
	for _, deleteEffect := range a.DeleteEffects {
		if deleteEffect.IsFact() {
			s.SetFalse(deleteEffect)
		}
	}
}

func (a *Action) Clone() (*Action, error) {
	frame, err := a.frame.Clone()
	if err != nil {
		return nil, err
	}
	signature, err := a.Signature.CloneInFrame(frame)
	if err != nil {
		return nil, err
	}
	act := Action{
		Signature:             signature,
		allPreconditions:      make([]*core.Predicate, len(a.allPreconditions)),
		PositivePreconditions: make([]*core.Predicate, len(a.PositivePreconditions)),
		NegativePreconditions: make([]*core.Predicate, len(a.NegativePreconditions)),
		AddEffects:            make([]*core.Predicate, len(a.AddEffects)),
		DeleteEffects:         make([]*core.Predicate, len(a.DeleteEffects)),
		frame:                 frame,
	}
	for i, precond := range a.PositivePreconditions {
		cloned, err := precond.CloneInFrame(frame)
		if err != nil {
			return nil, err
		}
		act.PositivePreconditions[i] = cloned
		act.allPreconditions[i] = act.PositivePreconditions[i]
	}
	for i, precond := range a.NegativePreconditions {
		cloned, err := precond.CloneInFrame(frame)
		if err != nil {
			return nil, err
		}
		act.NegativePreconditions[i] = cloned
		allIndex := i + len(a.PositivePreconditions)
		clonedAll, err := a.allPreconditions[allIndex].CloneInFrame(frame)
		if err != nil {
			return nil, err
		}
		act.allPreconditions[allIndex] = clonedAll
	}
	for i, effect := range a.AddEffects {
		cloned, err := effect.CloneInFrame(frame)
		if err != nil {
			return nil, err
		}
		act.AddEffects[i] = cloned
	}
	for i, effect := range a.DeleteEffects {
		cloned, err := effect.CloneInFrame(frame)
		if err != nil {
			return nil, err
		}
		act.DeleteEffects[i] = cloned
	}
	return &act, nil
}
