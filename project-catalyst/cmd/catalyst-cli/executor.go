package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/abiolaogu/VAS/project-catalyst/cmd/catalyst-cli/client"
	"github.com/fatih/color"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

// Helper functions for output formatting
var (
	successColor = color.New(color.FgGreen, color.Bold)
	errorColor   = color.New(color.FgRed, color.Bold)
	warnColor    = color.New(color.FgYellow)
	infoColor    = color.New(color.FgCyan)
)

func getClient() *client.Client {
	apiURL := viper.GetString("api_url")
	apiKey := viper.GetString("api_key")
	tenantID := viper.GetString("tenant_id")

	if apiKey == "" {
		errorColor.Println("Error: API key not configured. Run 'catalyst init' first.")
		os.Exit(1)
	}

	return client.NewClient(apiURL, apiKey, tenantID)
}

func executeWorkflowCreate(cmd *cobra.Command, args []string) error {
	name := args[0]
	ctx := context.Background()
	c := getClient()

	// Check if AI generation is requested
	aiPrompt, _ := cmd.Flags().GetString("ai")
	if aiPrompt != "" {
		return createWorkflowWithAI(ctx, c, name, aiPrompt)
	}

	// Check if template is requested
	template, _ := cmd.Flags().GetString("template")
	if template != "" {
		return createWorkflowFromTemplate(ctx, c, name, template)
	}

	// Check if interactive mode
	interactive, _ := cmd.Flags().GetBool("interactive")
	if interactive {
		return createWorkflowInteractive(ctx, c, name)
	}

	// Check if file is provided
	file, _ := cmd.Flags().GetString("file")
	if file == "" {
		return fmt.Errorf("either --file, --ai, --template, or --interactive must be specified")
	}

	return createWorkflowFromFile(ctx, c, name, file)
}

func createWorkflowWithAI(ctx context.Context, c *client.Client, name, prompt string) error {
	infoColor.Printf("🤖 Generating workflow using AI...\n")
	infoColor.Printf("Prompt: %s\n\n", prompt)

	workflow, err := c.GenerateWorkflowWithAI(ctx, prompt)
	if err != nil {
		return fmt.Errorf("failed to generate workflow: %w", err)
	}

	workflow.Name = name

	// Validate the generated workflow
	infoColor.Println("✓ Workflow generated successfully")
	infoColor.Println("Validating workflow...")

	validation, err := c.ValidateWorkflow(ctx, workflow)
	if err != nil {
		return fmt.Errorf("failed to validate workflow: %w", err)
	}

	if !validation.Valid {
		errorColor.Println("Workflow validation failed:")
		for _, err := range validation.Errors {
			fmt.Printf("  • %s: %s\n", err.Field, err.Message)
		}
		return fmt.Errorf("workflow validation failed")
	}

	infoColor.Println("✓ Workflow validated successfully")

	// Create the workflow
	created, err := c.CreateWorkflow(ctx, workflow)
	if err != nil {
		return fmt.Errorf("failed to create workflow: %w", err)
	}

	successColor.Printf("✓ Workflow '%s' created successfully!\n", created.Name)
	fmt.Printf("ID: %s\n", created.ID)
	fmt.Printf("Nodes: %d\n", len(created.Nodes))
	fmt.Printf("\nTo execute: catalyst execute %s\n", created.ID)

	return nil
}

func createWorkflowFromTemplate(ctx context.Context, c *client.Client, name, templateID string) error {
	infoColor.Printf("📋 Creating workflow from template '%s'...\n", templateID)

	template, err := c.GetTemplate(ctx, templateID)
	if err != nil {
		return fmt.Errorf("failed to get template: %w", err)
	}

	workflow := template.Workflow
	workflow.Name = name
	workflow.ID = ""

	created, err := c.CreateWorkflow(ctx, &workflow)
	if err != nil {
		return fmt.Errorf("failed to create workflow: %w", err)
	}

	successColor.Printf("✓ Workflow '%s' created from template!\n", created.Name)
	fmt.Printf("ID: %s\n", created.ID)
	fmt.Printf("Template: %s\n", template.Name)

	return nil
}

func createWorkflowFromFile(ctx context.Context, c *client.Client, name, file string) error {
	infoColor.Printf("📄 Loading workflow from file '%s'...\n", file)

	data, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	var workflow client.Workflow

	// Determine file type by extension
	ext := strings.ToLower(filepath.Ext(file))
	switch ext {
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(data, &workflow); err != nil {
			return fmt.Errorf("failed to parse YAML: %w", err)
		}
	case ".json":
		if err := json.Unmarshal(data, &workflow); err != nil {
			return fmt.Errorf("failed to parse JSON: %w", err)
		}
	default:
		return fmt.Errorf("unsupported file format: %s (use .yaml or .json)", ext)
	}

	workflow.Name = name

	created, err := c.CreateWorkflow(ctx, &workflow)
	if err != nil {
		return fmt.Errorf("failed to create workflow: %w", err)
	}

	successColor.Printf("✓ Workflow '%s' created successfully!\n", created.Name)
	fmt.Printf("ID: %s\n", created.ID)

	return nil
}

func createWorkflowInteractive(ctx context.Context, c *client.Client, name string) error {
	infoColor.Println("🎨 Interactive workflow builder")
	infoColor.Println("This feature will open a visual workflow builder in your browser.")
	infoColor.Println("Coming soon in the next release!")

	return fmt.Errorf("interactive mode not yet implemented")
}

func executeWorkflowUpdate(cmd *cobra.Command, args []string) error {
	id := args[0]
	ctx := context.Background()
	c := getClient()

	file, _ := cmd.Flags().GetString("file")
	if file == "" {
		return fmt.Errorf("--file flag is required")
	}

	data, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	var workflow client.Workflow
	ext := strings.ToLower(filepath.Ext(file))

	switch ext {
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(data, &workflow); err != nil {
			return fmt.Errorf("failed to parse YAML: %w", err)
		}
	case ".json":
		if err := json.Unmarshal(data, &workflow); err != nil {
			return fmt.Errorf("failed to parse JSON: %w", err)
		}
	default:
		return fmt.Errorf("unsupported file format: %s", ext)
	}

	updated, err := c.UpdateWorkflow(ctx, id, &workflow)
	if err != nil {
		return fmt.Errorf("failed to update workflow: %w", err)
	}

	successColor.Printf("✓ Workflow '%s' updated successfully!\n", updated.Name)
	return nil
}

func executeWorkflowDelete(cmd *cobra.Command, args []string) error {
	id := args[0]
	ctx := context.Background()
	c := getClient()

	if err := c.DeleteWorkflow(ctx, id); err != nil {
		return fmt.Errorf("failed to delete workflow: %w", err)
	}

	successColor.Printf("✓ Workflow '%s' deleted successfully!\n", id)
	return nil
}

func executeWorkflowList(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	c := getClient()

	workflows, err := c.ListWorkflows(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to list workflows: %w", err)
	}

	if len(workflows) == 0 {
		infoColor.Println("No workflows found. Create one with 'catalyst create'")
		return nil
	}

	// Display as table
	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"ID", "Name", "Nodes", "Status", "Created"})
	table.SetBorder(false)
	table.SetHeaderColor(
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
		tablewriter.Colors{tablewriter.Bold, tablewriter.FgCyanColor},
	)

	for _, w := range workflows {
		table.Append([]string{
			w.ID,
			w.Name,
			fmt.Sprintf("%d", len(w.Nodes)),
			w.Status,
			w.CreatedAt.Format("2006-01-02"),
		})
	}

	table.Render()
	fmt.Printf("\nTotal: %d workflows\n", len(workflows))

	return nil
}

func executeWorkflowGet(cmd *cobra.Command, args []string) error {
	id := args[0]
	ctx := context.Background()
	c := getClient()

	workflow, err := c.GetWorkflow(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get workflow: %w", err)
	}

	// Display workflow details
	fmt.Println(strings.Repeat("=", 60))
	successColor.Printf("Workflow: %s\n", workflow.Name)
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("ID:          %s\n", workflow.ID)
	fmt.Printf("Version:     %s\n", workflow.Version)
	fmt.Printf("Status:      %s\n", workflow.Status)
	fmt.Printf("Description: %s\n", workflow.Description)
	fmt.Printf("Nodes:       %d\n", len(workflow.Nodes))
	fmt.Printf("Edges:       %d\n", len(workflow.Edges))
	fmt.Printf("Created:     %s\n", workflow.CreatedAt.Format(time.RFC3339))
	fmt.Printf("Updated:     %s\n", workflow.UpdatedAt.Format(time.RFC3339))

	if len(workflow.Tags) > 0 {
		fmt.Printf("Tags:        %s\n", strings.Join(workflow.Tags, ", "))
	}

	fmt.Println("\nNodes:")
	for i, node := range workflow.Nodes {
		fmt.Printf("  %d. [%s] %s\n", i+1, node.Type, node.Name)
	}

	return nil
}

func executeWorkflowExecute(cmd *cobra.Command, args []string) error {
	id := args[0]
	ctx := context.Background()
	c := getClient()

	var input map[string]interface{}

	dataStr, _ := cmd.Flags().GetString("data")
	if dataStr != "" {
		if err := json.Unmarshal([]byte(dataStr), &input); err != nil {
			return fmt.Errorf("failed to parse input data: %w", err)
		}
	}

	infoColor.Printf("🚀 Executing workflow '%s'...\n", id)

	execution, err := c.ExecuteWorkflow(ctx, id, input)
	if err != nil {
		return fmt.Errorf("failed to execute workflow: %w", err)
	}

	fmt.Printf("Execution ID: %s\n", execution.ID)
	fmt.Printf("Status: %s\n", execution.Status)

	wait, _ := cmd.Flags().GetBool("wait")
	if wait {
		return waitForExecution(ctx, c, execution.ID)
	}

	fmt.Printf("\nTo view logs: catalyst logs %s\n", execution.ID)

	return nil
}

func waitForExecution(ctx context.Context, c *client.Client, execID string) error {
	infoColor.Println("\nWaiting for execution to complete...")

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			exec, err := c.GetExecution(ctx, execID)
			if err != nil {
				return fmt.Errorf("failed to get execution status: %w", err)
			}

			fmt.Printf("\rStatus: %s", exec.Status)

			if exec.Status == "completed" {
				fmt.Println()
				successColor.Println("✓ Execution completed successfully!")
				fmt.Printf("Duration: %dms\n", exec.Duration)
				if exec.Output != nil {
					fmt.Println("\nOutput:")
					outputJSON, _ := json.MarshalIndent(exec.Output, "", "  ")
					fmt.Println(string(outputJSON))
				}
				return nil
			}

			if exec.Status == "failed" {
				fmt.Println()
				errorColor.Println("✗ Execution failed!")
				fmt.Printf("Error: %s\n", exec.Error)
				return fmt.Errorf("execution failed")
			}
		}
	}
}

func executeWorkflowValidate(cmd *cobra.Command, args []string) error {
	file := args[0]
	ctx := context.Background()
	c := getClient()

	data, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	var workflow client.Workflow
	ext := strings.ToLower(filepath.Ext(file))

	switch ext {
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(data, &workflow); err != nil {
			return fmt.Errorf("failed to parse YAML: %w", err)
		}
	case ".json":
		if err := json.Unmarshal(data, &workflow); err != nil {
			return fmt.Errorf("failed to parse JSON: %w", err)
		}
	default:
		return fmt.Errorf("unsupported file format: %s", ext)
	}

	validation, err := c.ValidateWorkflow(ctx, &workflow)
	if err != nil {
		return fmt.Errorf("validation request failed: %w", err)
	}

	if validation.Valid {
		successColor.Println("✓ Workflow is valid!")
		return nil
	}

	errorColor.Println("✗ Workflow validation failed:")
	for _, verr := range validation.Errors {
		fmt.Printf("  • %s: %s\n", verr.Field, verr.Message)
	}

	return fmt.Errorf("validation failed")
}

// Placeholder implementations for other commands
func executeDeploy(cmd *cobra.Command, args []string) error {
	return fmt.Errorf("deploy command not yet implemented")
}

func executeLogs(cmd *cobra.Command, args []string) error {
	id := args[0]
	ctx := context.Background()
	c := getClient()

	logs, err := c.GetExecutionLogs(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get logs: %w", err)
	}

	for _, log := range logs {
		levelColor := color.New(color.FgWhite)
		switch log.Level {
		case "error":
			levelColor = errorColor
		case "warn":
			levelColor = warnColor
		case "info":
			levelColor = infoColor
		}

		levelColor.Printf("[%s] ", strings.ToUpper(log.Level))
		fmt.Printf("%s - %s\n", log.Timestamp.Format("15:04:05"), log.Message)
	}

	return nil
}

func executeMetrics(cmd *cobra.Command, args []string) error {
	id := args[0]
	ctx := context.Background()
	c := getClient()

	metrics, err := c.GetWorkflowMetrics(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get metrics: %w", err)
	}

	fmt.Println(strings.Repeat("=", 60))
	successColor.Printf("Metrics for Workflow: %s\n", id)
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("Total Executions:      %d\n", metrics.TotalExecutions)
	fmt.Printf("Successful:            %d\n", metrics.SuccessfulExecutions)
	fmt.Printf("Failed:                %d\n", metrics.FailedExecutions)
	fmt.Printf("Success Rate:          %.2f%%\n", metrics.SuccessRate*100)
	fmt.Printf("Avg Duration:          %.2fms\n", metrics.AvgDurationMs)
	fmt.Printf("P50 Duration:          %.2fms\n", metrics.P50DurationMs)
	fmt.Printf("P95 Duration:          %.2fms\n", metrics.P95DurationMs)
	fmt.Printf("P99 Duration:          %.2fms\n", metrics.P99DurationMs)

	return nil
}

func executeInit(cmd *cobra.Command, args []string) error {
	// Interactive configuration setup
	infoColor.Println("🚀 Catalyst CLI Initialization")
	fmt.Println("\nThis will configure your CLI to connect to the Catalyst Platform.")

	// This would normally prompt for inputs
	// For now, just create a default config

	home, _ := os.UserHomeDir()
	configDir := filepath.Join(home, ".catalyst")

	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	configPath := filepath.Join(configDir, "config.yaml")

	defaultConfig := `# Catalyst Platform Configuration
api_url: http://localhost:8080
api_key: your-api-key-here
tenant_id: your-tenant-id-here
region: us-east
format: table
verbose: false
`

	if err := os.WriteFile(configPath, []byte(defaultConfig), 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	successColor.Printf("✓ Configuration file created at: %s\n", configPath)
	warnColor.Println("\nPlease edit the config file and add your API credentials.")

	return nil
}

func executeAI(cmd *cobra.Command, args []string) error {
	return fmt.Errorf("AI command not yet implemented")
}

func executeAIGenerate(cmd *cobra.Command, args []string) error {
	prompt := args[0]
	ctx := context.Background()
	c := getClient()

	return createWorkflowWithAI(ctx, c, "ai-generated", prompt)
}

func executeAIOptimize(cmd *cobra.Command, args []string) error {
	id := args[0]
	ctx := context.Background()
	c := getClient()

	infoColor.Printf("🤖 Optimizing workflow '%s' using AI...\n", id)

	optimized, err := c.OptimizeWorkflow(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to optimize workflow: %w", err)
	}

	successColor.Println("✓ Workflow optimized successfully!")
	fmt.Printf("Optimizations applied: %d nodes modified\n", len(optimized.Nodes))

	return nil
}

func executeAIExplain(cmd *cobra.Command, args []string) error {
	id := args[0]
	ctx := context.Background()
	c := getClient()

	infoColor.Printf("🤖 Explaining workflow '%s'...\n\n", id)

	explanation, err := c.ExplainWorkflow(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to explain workflow: %w", err)
	}

	fmt.Println(explanation)

	return nil
}

func executeAIDebug(cmd *cobra.Command, args []string) error {
	return fmt.Errorf("AI debug command not yet implemented")
}

func executeTemplateList(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	c := getClient()

	category, _ := cmd.Flags().GetString("category")

	templates, err := c.ListTemplates(ctx, category)
	if err != nil {
		return fmt.Errorf("failed to list templates: %w", err)
	}

	table := tablewriter.NewWriter(os.Stdout)
	table.SetHeader([]string{"ID", "Name", "Category", "Description"})
	table.SetBorder(false)

	for _, t := range templates {
		table.Append([]string{
			t.ID,
			t.Name,
			t.Category,
			truncate(t.Description, 50),
		})
	}

	table.Render()
	fmt.Printf("\nTotal: %d templates\n", len(templates))

	return nil
}

func executeTemplateGet(cmd *cobra.Command, args []string) error {
	id := args[0]
	ctx := context.Background()
	c := getClient()

	template, err := c.GetTemplate(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get template: %w", err)
	}

	fmt.Println(strings.Repeat("=", 60))
	successColor.Printf("Template: %s\n", template.Name)
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("ID:          %s\n", template.ID)
	fmt.Printf("Category:    %s\n", template.Category)
	fmt.Printf("Description: %s\n", template.Description)
	fmt.Printf("Nodes:       %d\n", len(template.Workflow.Nodes))

	return nil
}

func executeTemplateSearch(cmd *cobra.Command, args []string) error {
	return fmt.Errorf("template search not yet implemented")
}

func executeExport(cmd *cobra.Command, args []string) error {
	id := args[0]
	ctx := context.Background()
	c := getClient()

	workflow, err := c.GetWorkflow(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get workflow: %w", err)
	}

	output, _ := cmd.Flags().GetString("output")
	format, _ := cmd.Flags().GetString("format")

	var data []byte

	switch format {
	case "yaml":
		data, err = yaml.Marshal(workflow)
	case "json":
		data, err = json.MarshalIndent(workflow, "", "  ")
	default:
		return fmt.Errorf("unsupported format: %s", format)
	}

	if err != nil {
		return fmt.Errorf("failed to marshal workflow: %w", err)
	}

	if output == "" {
		fmt.Println(string(data))
		return nil
	}

	if err := os.WriteFile(output, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	successColor.Printf("✓ Workflow exported to: %s\n", output)

	return nil
}

func executeImport(cmd *cobra.Command, args []string) error {
	return fmt.Errorf("import command not yet implemented")
}

func executeDiff(cmd *cobra.Command, args []string) error {
	return fmt.Errorf("diff command not yet implemented")
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
