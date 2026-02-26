package manager

import (
	"fmt"
	"strings"
	"time"
)

// AgentDoc represents the agent.md documentation structure
type AgentDoc struct {
	Title              string
	ProjectName        string
	Description        string
	CreatedAt          time.Time
	LastUpdatedAt      time.Time
	Agents             []AgentInfo
	WorkflowSteps      []WorkflowStep
	Learnings          []Learning
	CurrentProgress    Progress
	QualityChecks      []QualityCheck
	CommonGotchas      []string
	ProjectConventions []string
}

// AgentInfo contains information about each agent
type AgentInfo struct {
	Name           string
	Role           string
	Responsibility string
	SystemPrompt   string
	Temperature    float32
	MaxTokens      int32
}

// WorkflowStep represents a step in the agent workflow
type WorkflowStep struct {
	Order  int
	Agent  string
	Task   string
	Input  string
	Output string
	Status string // "not-started", "in-progress", "completed", "failed"
	Notes  string
}

// Learning represents learnings from previous iterations
type Learning struct {
	Date        time.Time
	Agent       string
	Pattern     string
	Description string
	Impact      string
}

// Progress tracks the current iteration progress
type Progress struct {
	Iteration     int
	TotalSteps    int
	CompletedSeps int
	CurrentAgent  string
	Status        string // "not-started", "in-progress", "completed", "failed"
	LastUpdate    time.Time
}

// QualityCheck represents a quality check that must pass
type QualityCheck struct {
	Name     string
	Command  string
	Required bool
	Status   string // "not-run", "passed", "failed"
	Output   string
}

// NewAgentDoc creates a new agent documentation
func NewAgentDoc(projectName string) *AgentDoc {
	return &AgentDoc{
		Title:         "Agent Workflow Documentation",
		ProjectName:   projectName,
		CreatedAt:     time.Now(),
		LastUpdatedAt: time.Now(),
		Agents:        []AgentInfo{},
		WorkflowSteps: []WorkflowStep{},
		Learnings:     []Learning{},
		QualityChecks: []QualityCheck{},
		CommonGotchas: []string{},
	}
}

// AddAgent adds agent information to the documentation
func (ad *AgentDoc) AddAgent(name, role, responsibility, systemPrompt string, temp float32, tokens int32) {
	ad.Agents = append(ad.Agents, AgentInfo{
		Name:           name,
		Role:           role,
		Responsibility: responsibility,
		SystemPrompt:   systemPrompt,
		Temperature:    temp,
		MaxTokens:      tokens,
	})
}

// AddWorkflowStep adds a workflow step
func (ad *AgentDoc) AddWorkflowStep(agent, task, input string) {
	step := WorkflowStep{
		Order:  len(ad.WorkflowSteps) + 1,
		Agent:  agent,
		Task:   task,
		Input:  input,
		Status: "not-started",
	}
	ad.WorkflowSteps = append(ad.WorkflowSteps, step)
}

// CompleteStep marks a workflow step as completed
func (ad *AgentDoc) CompleteStep(order int, output string) error {
	for i, step := range ad.WorkflowSteps {
		if step.Order == order {
			ad.WorkflowSteps[i].Status = "completed"
			ad.WorkflowSteps[i].Output = output
			ad.LastUpdatedAt = time.Now()
			return nil
		}
	}
	return fmt.Errorf("step %d not found", order)
}

// AddLearning records a learning from this iteration
func (ad *AgentDoc) AddLearning(agent, pattern, description, impact string) {
	ad.Learnings = append(ad.Learnings, Learning{
		Date:        time.Now(),
		Agent:       agent,
		Pattern:     pattern,
		Description: description,
		Impact:      impact,
	})
	ad.LastUpdatedAt = time.Now()
}

// AddGotcha adds a common gotcha/pitfall
func (ad *AgentDoc) AddGotcha(gotcha string) {
	ad.CommonGotchas = append(ad.CommonGotchas, gotcha)
	ad.LastUpdatedAt = time.Now()
}

// AddConvention adds a project convention
func (ad *AgentDoc) AddConvention(convention string) {
	ad.ProjectConventions = append(ad.ProjectConventions, convention)
	ad.LastUpdatedAt = time.Now()
}

// UpdateProgress updates the current progress
func (ad *AgentDoc) UpdateProgress(iteration, completed int, currentAgent, status string) {
	ad.CurrentProgress = Progress{
		Iteration:     iteration,
		TotalSteps:    len(ad.WorkflowSteps),
		CompletedSeps: completed,
		CurrentAgent:  currentAgent,
		Status:        status,
		LastUpdate:    time.Now(),
	}
	ad.LastUpdatedAt = time.Now()
}

// AddQualityCheck adds a quality check requirement
func (ad *AgentDoc) AddQualityCheck(name, command string, required bool) {
	ad.QualityChecks = append(ad.QualityChecks, QualityCheck{
		Name:     name,
		Command:  command,
		Required: required,
		Status:   "not-run",
	})
}

// ToMarkdown converts the agent documentation to Markdown format
func (ad *AgentDoc) ToMarkdown() string {
	var sb strings.Builder

	// Header
	sb.WriteString(fmt.Sprintf("# %s\n\n", ad.Title))
	sb.WriteString(fmt.Sprintf("**Project:** %s\n\n", ad.ProjectName))
	if ad.Description != "" {
		sb.WriteString(fmt.Sprintf("**Description:** %s\n\n", ad.Description))
	}

	// Metadata
	sb.WriteString(fmt.Sprintf("- **Created:** %s\n", ad.CreatedAt.Format("2006-01-02 15:04:05")))
	sb.WriteString(fmt.Sprintf("- **Last Updated:** %s\n\n", ad.LastUpdatedAt.Format("2006-01-02 15:04:05")))

	// Agents
	if len(ad.Agents) > 0 {
		sb.WriteString("## Agents\n\n")
		for _, agent := range ad.Agents {
			sb.WriteString(fmt.Sprintf("### %s\n\n", agent.Name))
			sb.WriteString(fmt.Sprintf("**Role:** %s\n\n", agent.Role))
			sb.WriteString(fmt.Sprintf("**Responsibility:** %s\n\n", agent.Responsibility))
			sb.WriteString(fmt.Sprintf("**Temperature:** %.1f | **Max Tokens:** %d\n\n", agent.Temperature, agent.MaxTokens))
			sb.WriteString(fmt.Sprintf("**System Prompt:**\n```\n%s\n```\n\n", agent.SystemPrompt))
		}
	}

	// Workflow Steps
	if len(ad.WorkflowSteps) > 0 {
		sb.WriteString("## Workflow Steps\n\n")
		for _, step := range ad.WorkflowSteps {
			sb.WriteString(fmt.Sprintf("### Step %d: %s (%s)\n\n", step.Order, step.Task, step.Agent))
			sb.WriteString(fmt.Sprintf("**Status:** %s\n\n", step.Status))
			if step.Input != "" {
				sb.WriteString(fmt.Sprintf("**Input:**\n```\n%s\n```\n\n", step.Input))
			}
			if step.Output != "" {
				sb.WriteString(fmt.Sprintf("**Output:**\n```\n%s\n```\n\n", step.Output))
			}
			if step.Notes != "" {
				sb.WriteString(fmt.Sprintf("**Notes:** %s\n\n", step.Notes))
			}
		}
	}

	// Progress
	if ad.CurrentProgress.Iteration > 0 {
		sb.WriteString("## Current Progress\n\n")
		sb.WriteString(fmt.Sprintf("- **Iteration:** %d\n", ad.CurrentProgress.Iteration))
		sb.WriteString(fmt.Sprintf("- **Completed Steps:** %d/%d\n", ad.CurrentProgress.CompletedSeps, ad.CurrentProgress.TotalSteps))
		sb.WriteString(fmt.Sprintf("- **Current Agent:** %s\n", ad.CurrentProgress.CurrentAgent))
		sb.WriteString(fmt.Sprintf("- **Status:** %s\n", ad.CurrentProgress.Status))
		sb.WriteString(fmt.Sprintf("- **Last Update:** %s\n\n", ad.CurrentProgress.LastUpdate.Format("2006-01-02 15:04:05")))
	}

	// Quality Checks
	if len(ad.QualityChecks) > 0 {
		sb.WriteString("## Quality Checks\n\n")
		for _, check := range ad.QualityChecks {
			required := ""
			if check.Required {
				required = " (Required)"
			}
			sb.WriteString(fmt.Sprintf("- **%s**%s: Status: %s\n", check.Name, required, check.Status))
			if check.Command != "" {
				sb.WriteString(fmt.Sprintf("  - Command: `%s`\n", check.Command))
			}
			if check.Output != "" {
				sb.WriteString(fmt.Sprintf("  - Output: %s\n", strings.TrimSpace(check.Output)))
			}
		}
		sb.WriteString("\n")
	}

	// Learnings
	if len(ad.Learnings) > 0 {
		sb.WriteString("## Learnings from Previous Iterations\n\n")
		for _, learning := range ad.Learnings {
			sb.WriteString(fmt.Sprintf("### %s (%s)\n\n", learning.Pattern, learning.Agent))
			sb.WriteString(fmt.Sprintf("**Date:** %s\n\n", learning.Date.Format("2006-01-02")))
			sb.WriteString(fmt.Sprintf("**Description:** %s\n\n", learning.Description))
			sb.WriteString(fmt.Sprintf("**Impact:** %s\n\n", learning.Impact))
		}
	}

	// Common Gotchas
	if len(ad.CommonGotchas) > 0 {
		sb.WriteString("## Common Gotchas\n\n")
		for _, gotcha := range ad.CommonGotchas {
			sb.WriteString(fmt.Sprintf("- %s\n", gotcha))
		}
		sb.WriteString("\n")
	}

	// Project Conventions
	if len(ad.ProjectConventions) > 0 {
		sb.WriteString("## Project Conventions\n\n")
		for _, convention := range ad.ProjectConventions {
			sb.WriteString(fmt.Sprintf("- %s\n", convention))
		}
		sb.WriteString("\n")
	}

	return sb.String()
}
