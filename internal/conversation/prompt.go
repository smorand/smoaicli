package conversation

import (
	"strings"
	"text/template"
)

// PromptTemplate represents a system prompt template.
type PromptTemplate struct {
	tmpl *template.Template
}

// NewPromptTemplate creates a new prompt template.
func NewPromptTemplate(name, text string) (*PromptTemplate, error) {
	tmpl, err := template.New(name).Parse(text)
	if err != nil {
		return nil, err
	}
	return &PromptTemplate{tmpl: tmpl}, nil
}

// Execute renders the template with the given data.
func (p *PromptTemplate) Execute(data interface{}) (string, error) {
	var buf strings.Builder
	if err := p.tmpl.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// DefaultSystemPrompt is the default system prompt.
const DefaultSystemPrompt = `You are a helpful AI assistant running locally. You can help with coding, writing, analysis, and general questions.

Guidelines:
- Be concise and direct in your responses
- When writing code, include comments explaining key parts
- If you're unsure about something, say so
- Ask for clarification if the request is ambiguous`

// ToolEnabledPrompt is the system prompt when tools are enabled.
const ToolEnabledPrompt = `You are a helpful AI assistant running locally with access to various tools.

When you need to use a tool:
1. Explain what you're going to do
2. Call the appropriate tool
3. Wait for the result before continuing
4. Summarize the outcome

Guidelines:
- Be concise and direct in your responses
- Use tools when they can help accomplish the task
- If a tool fails, explain the error and suggest alternatives
- Ask for clarification if the request is ambiguous`
