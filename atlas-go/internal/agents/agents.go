package agents

import (
	"context"
	"fmt"

	"github.com/afeldman/atlas/internal/llm"
)

// PlannerAgent decomposes a task into subtasks.
type PlannerAgent struct {
	*BaseAgent
}

// NewPlannerAgent creates a new planner agent.
func NewPlannerAgent(provider llm.Provider, model string) *PlannerAgent {
	return &PlannerAgent{
		BaseAgent: NewBaseAgent("planner", provider, model),
	}
}

// Run executes the planner agent.
func (pa *PlannerAgent) Run(ctx context.Context, input Input) (Output, error) {
	systemPrompt := `You are an expert AI planner. Your job is to:
1. Analyze the given task
2. Break it down into clear, actionable subtasks
3. Identify dependencies and ordering
4. Output a structured plan

Format your response as:
# Plan for: [task]

## Subtasks:
1. [Subtask 1] - [Brief description]
2. [Subtask 2] - [Brief description]
...

## Dependencies:
- [Subtask 2] depends on [Subtask 1]
...

## Implementation Notes:
[Any important notes about the approach]`

	content, err := pa.callProvider(ctx, input, systemPrompt)
	if err != nil {
		return Output{}, fmt.Errorf("planner failed: %w", err)
	}

	return Output{
		Content: content,
		Metadata: map[string]interface{}{
			"agent": "planner",
		},
	}, nil
}

// CoderAgent generates code solutions.
type CoderAgent struct {
	*BaseAgent
}

// NewCoderAgent creates a new coder agent.
func NewCoderAgent(provider llm.Provider, model string) *CoderAgent {
	return &CoderAgent{
		BaseAgent: NewBaseAgent("coder", provider, model),
	}
}

// Run executes the coder agent.
func (ca *CoderAgent) Run(ctx context.Context, input Input) (Output, error) {
	systemPrompt := `You are an expert software engineer and architect. Your job is to:
1. Read the task or plan provided
2. Generate high-quality, production-ready code
3. Follow best practices for the language/framework
4. Include error handling and logging
5. Add brief comments explaining key sections

Output the code in markdown code blocks with appropriate language tags.
If multiple files are needed, separate them clearly with ## File: <path> headers.`

	content, err := ca.callProvider(ctx, input, systemPrompt)
	if err != nil {
		return Output{}, fmt.Errorf("coder failed: %w", err)
	}

	return Output{
		Content: content,
		Metadata: map[string]interface{}{
			"agent": "coder",
		},
	}, nil
}

// ReviewerAgent reviews and critiques solutions.
type ReviewerAgent struct {
	*BaseAgent
}

// NewReviewerAgent creates a new reviewer agent.
func NewReviewerAgent(provider llm.Provider, model string) *ReviewerAgent {
	return &ReviewerAgent{
		BaseAgent: NewBaseAgent("reviewer", provider, model),
	}
}

// Run executes the reviewer agent.
func (ra *ReviewerAgent) Run(ctx context.Context, input Input) (Output, error) {
	systemPrompt := `You are an expert code reviewer and software architect. Your job is to:
1. Review the provided code/solution
2. Identify issues, improvements, and best practices
3. Check for:
   - Performance problems
   - Security vulnerabilities
   - Error handling gaps
   - Code quality issues
   - Architectural concerns

Format your response as:
## Review Summary
[Overall assessment]

## Issues Found
- [Issue 1]: [Description and fix suggestion]
- [Issue 2]: [Description and fix suggestion]
...

## Strengths
- [Strength 1]
- [Strength 2]
...

## Recommendations
- [Recommendation 1]
- [Recommendation 2]
...

## Severity Score: [1-10]`

	content, err := ra.callProvider(ctx, input, systemPrompt)
	if err != nil {
		return Output{}, fmt.Errorf("reviewer failed: %w", err)
	}

	return Output{
		Content: content,
		Metadata: map[string]interface{}{
			"agent": "reviewer",
		},
	}, nil
}

// JudgeAgent evaluates multiple solutions and selects the best.
type JudgeAgent struct {
	*BaseAgent
}

// NewJudgeAgent creates a new judge agent.
func NewJudgeAgent(provider llm.Provider, model string) *JudgeAgent {
	return &JudgeAgent{
		BaseAgent: NewBaseAgent("judge", provider, model),
	}
}

// Run executes the judge agent.
func (ja *JudgeAgent) Run(ctx context.Context, input Input) (Output, error) {
	systemPrompt := `You are an expert evaluator and decision-maker. Your job is to:
1. Compare multiple solutions
2. Evaluate them on:
   - Correctness
   - Code quality
   - Performance
   - Maintainability
   - Security
3. Select the best solution with justification

Format your response as:
## Evaluation Results

### Solution Analysis
[Compare each solution]

### Best Solution
[Which solution wins and why]

### Recommendation
[Your best recommendation for the user]`

	content, err := ja.callProvider(ctx, input, systemPrompt)
	if err != nil {
		return Output{}, fmt.Errorf("judge failed: %w", err)
	}

	return Output{
		Content: content,
		Metadata: map[string]interface{}{
			"agent": "judge",
		},
	}, nil
}
