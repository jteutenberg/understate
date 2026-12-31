package planning_test

import (
	"bufio"
	"fmt"
	"os"
	"testing"

	"github.com/jteutenberg/understate/actions"
	"github.com/jteutenberg/understate/core"
	"github.com/jteutenberg/understate/io"
	"github.com/jteutenberg/understate/knowledgebase"
	"github.com/jteutenberg/understate/planning"
)

func TestPlan1(t *testing.T) {
	goal := "contains(shot1, cocktail4), contains(shot2, cocktail2), contains(shot3, cocktail3),contains(shot4, cocktail1)"
	makePlan("../tests/plan1.txt", "../tests/plan1a.txt", goal, t)
}
func makePlan(domainFile string, problemFile string, goal string, t *testing.T) {
	kb := knowledgebase.NewKnowledgeBase()
	kb.MaxDepth = 15
	// prepare for action
	actionSet := actions.NewActionSet()

	file, err := os.Open(domainFile)
	if err != nil {
		t.Fatalf("failed to open test input file: %v", err)
	}
	defer file.Close()
	parser := io.NewPredicateReader([]byte{knowledgebase.ActionSeparator, knowledgebase.RuleSeparator},
		[]byte{knowledgebase.AssertTerminator, knowledgebase.CommandTerminator, knowledgebase.QueryTerminator})
	tokens := parser.Parse(bufio.NewReader(file))
	for token := range tokens {
		_, _, actionDefinition, _, err := kb.Process(token)
		if err != nil {
			fmt.Println(err)
			return
		}
		if actionDefinition != nil {
			fmt.Println("Action definition: ", actionDefinition.Signature.String())
			actionSet.AddAction(actionDefinition)
		}
	}

	file, err = os.Open(problemFile)
	if err != nil {
		t.Fatalf("failed to open test input file: %v", err)
	}
	defer file.Close()
	parser = io.NewPredicateReader([]byte{knowledgebase.ActionSeparator, knowledgebase.RuleSeparator},
		[]byte{knowledgebase.AssertTerminator, knowledgebase.CommandTerminator, knowledgebase.QueryTerminator})
	tokens = parser.Parse(bufio.NewReader(file))
	for token := range tokens {
		_, _, _, _, err := kb.Process(token)
		if err != nil {
			fmt.Println(err)
			return
		}
	}

	// parse goal predicates without adding as kb facts
	goalPreds, err := kb.ParsePredicates(goal, core.NewFrame())
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, goalPred := range goalPreds {
		fmt.Println("Goal predicate: ", goalPred.String())
	}

	plan := planning.NewPartialPlan(kb.State, goalPreds, nil)
	planning.BranchlessPlan(plan, actionSet)
}
