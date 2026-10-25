package knowledgebase

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/jteutenberg/understate/core"
	"github.com/jteutenberg/understate/state"
)

// Holds when its argument does not unify with any true facts.
// Answers are always the argument itself.
var Not = &core.PredicateDefinition{
	Functor: "not",
	ArgDefinitions: []core.ArgumentDefinition{
		{
			Label: "P",
			Type:  nil,
		},
	},
}

var Eq = &core.PredicateDefinition{
	Functor: "eq",
	ArgDefinitions: []core.ArgumentDefinition{
		{
			Label: "A",
			Type:  nil,
		},
		{
			Label: "B",
			Type:  nil,
		},
	},
}

type KnowledgeBase struct {
	core.Answerer
	predicateDefinitions map[string]*core.PredicateDefinition
	State                state.State
	MaxDepth             int
	answerers            []core.Answerer
}

func NewKnowledgeBase() *KnowledgeBase {
	kb := &KnowledgeBase{
		predicateDefinitions: make(map[string]*core.PredicateDefinition),
		State:                state.NewState(),
		MaxDepth:             100,
		//TODO: each predicate definition could have its own ordering of answerers
		answerers: make([]core.Answerer, 0, 10),
	}
	kb.answerers = append(kb.answerers, kb.State)
	kb.AddPredicateDefinition(Not)
	kb.AddPredicateDefinition(Eq)
	return kb
}

// Duplicate is a shallow copy of the KnowledgeBase.
func (kb *KnowledgeBase) Duplicate() *KnowledgeBase {
	newKb := NewKnowledgeBase()
	newKb.predicateDefinitions = kb.predicateDefinitions
	newKb.State = kb.State
	newKb.MaxDepth = kb.MaxDepth
	newKb.answerers = kb.answerers
	return newKb
}

// EmptyDuplicate creates a new KnowledgeBase with the same predicate definitions
// as the original, but with a fresh state and no answerers.
func (kb *KnowledgeBase) EmptyDuplicate() *KnowledgeBase {
	newKb := NewKnowledgeBase()
	for _, def := range kb.predicateDefinitions {
		newKb.AddPredicateDefinition(def)
	}
	return newKb
}

func (kb *KnowledgeBase) AddPredicateDefinition(pdef *core.PredicateDefinition) {
	//check for existing definition. If they differ, report a conflict. Should this be an error?
	if existing, ok := kb.predicateDefinitions[pdef.Functor]; ok {
		if !existing.Equals(pdef) {
			fmt.Println("Conflict: ", existing.Functor, " already defined as ", existing.String(), " but now defined as ", pdef.String())
			return
		}
	}
	kb.predicateDefinitions[pdef.Functor] = pdef
	// add any new Types, and create special type predicates for them
	for _, argDef := range pdef.ArgDefinitions {
		if argDef.Type != nil && kb.predicateDefinitions[argDef.Type.Name] == nil {
			typePredicate := &core.PredicateDefinition{
				Functor: argDef.Type.Name,
				ArgDefinitions: []core.ArgumentDefinition{
					{
						Label: "X",
						Type:  nil,
					},
				},
			}
			kb.predicateDefinitions[argDef.Type.Name] = typePredicate
		}
	}
}

func (kb *KnowledgeBase) AddAtomic(name string, t *core.Type) {
	kb.State.GetAtomic(name, t)
}

func (kb *KnowledgeBase) AddAnswerer(answerer core.Answerer) {
	kb.answerers = append(kb.answerers, answerer)
}

func (kb *KnowledgeBase) SetTrue(p *core.Predicate) {
	kb.State.SetTrue(p)
}

func (kb *KnowledgeBase) Exists(p *core.Predicate, ctx core.QueryContext, history *core.SearchHistory) bool {
	answer := kb.Answer(p, core.NewFrame(), ctx, history)
	ans := <-answer
	if ctx.Err() != nil || ans == nil || ans == core.Terminate {
		return false
	}
	return true
}

func (kb *KnowledgeBase) argsKey(p *core.Predicate, mask []bool) (string, bool) {
	var sb strings.Builder
	for i, arg := range p.VarRefs {
		if mask[i] {
			continue
		}
		if a, ok := arg.Dereference().Ref.(*core.Atomic); ok {
			sb.WriteString(strconv.Itoa(int(a.Index)))
			sb.WriteString(",")
		} else {
			return "", true
		}
	}
	return sb.String(), false
}

func (kb *KnowledgeBase) GetName() string {
	return "KnowledgeBase"
}

func (kb *KnowledgeBase) Answer(p *core.Predicate, frame *core.Frame, ctx core.QueryContext, history *core.SearchHistory) <-chan *core.Predicate {
	answers := make(chan *core.Predicate, 1)
	if history.Contains(p) {
		close(answers)
		return answers
	}
	if history.Depth() > kb.MaxDepth {
		close(answers)
		return answers
	}

	go func() {
		if p.Definition == Not {
			subP := (p.VarRefs[0].Dereference().Ref).(*core.Predicate)
			if kb.Exists(subP, ctx, history) {
				answers <- core.Terminate
				close(answers)
				return
			}
			if ctx.Err() != nil {
				close(answers)
				return
			}
			answers <- p
			close(answers)
			return
		}
		if p.Definition == Eq {
			a := p.VarRefs[0]
			b := p.VarRefs[1]
			if a.CanUnify(b) {
				cp, err := p.CloneInFrame(frame)
				if err != nil {
					ctx.Fail(err)
					close(answers)
					return
				}
				cp.VarRefs[0].Unify(cp.VarRefs[1])
				answers <- cp
				// nothing else should do stuff with Eq predicates
				answers <- core.Terminate
				close(answers)
				return
			} else {
				answers <- core.Terminate
				close(answers)
				return
			}
		}
		sent := map[string]bool{}
		history = history.AddHistory(p)
		mask := make([]bool, len(p.VarRefs))
		for i := range mask {
			// ignore variables labelled with leading underscore
			mask[i] = p.VarRefs[i].Label[0] == '_'
		}
		//fmt.Println("Increased context depth to", searchCtx.depth, len(searchCtx.history))
	loopAnswerers:
		for _, answerer := range kb.answerers {
			subAnswer := answerer.Answer(p, frame, ctx, history)

			for {
				select {
				case <-ctx.Done():
					goto finished
				case ans := <-subAnswer:
					if ans == nil {
						// end of answers for this answerer
						continue loopAnswerers
					}
					argsKey, pass := kb.argsKey(ans, mask)
					if !pass && sent[argsKey] {
						continue
					}
					sent[argsKey] = true
					answers <- ans
					if ans == core.Terminate {
						goto finished
					}
					if p.IsFact() {
						// only one possible answer: a match
						goto finished
					}
				}
			}
		}
	finished:
		close(answers)
	}()
	return answers
}
