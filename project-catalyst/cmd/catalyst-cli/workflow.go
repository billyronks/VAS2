package main

import (
	"github.com/spf13/cobra"
)

var workflowCmd = &cobra.Command{
	Use:   "workflow",
	Short: "Manage workflows",
	Long:  "Create, update, delete, and manage workflows on the Catalyst Platform",
}

func init() {
	// Workflow subcommands
	workflowCmd.AddCommand(workflowCreateCmd)
	workflowCmd.AddCommand(workflowUpdateCmd)
	workflowCmd.AddCommand(workflowDeleteCmd)
	workflowCmd.AddCommand(workflowListCmd)
	workflowCmd.AddCommand(workflowGetCmd)
	workflowCmd.AddCommand(workflowExecuteCmd)
	workflowCmd.AddCommand(workflowValidateCmd)
}

var workflowCreateCmd = &cobra.Command{
	Use:   "create [name]",
	Short: "Create a new workflow",
	Long: `Create a new workflow from a YAML/JSON file or interactively.

Examples:
  # Create workflow from file
  catalyst workflow create my-workflow -f workflow.yaml

  # Create workflow interactively
  catalyst workflow create my-workflow --interactive

  # Create workflow from template
  catalyst workflow create my-workflow --template whatsapp-notification

  # Create workflow with AI assistance
  catalyst workflow create my-workflow --ai "Send WhatsApp message when form submitted"`,
	Args: cobra.ExactArgs(1),
	RunE: runWorkflowCreate,
}

var workflowUpdateCmd = &cobra.Command{
	Use:   "update [workflow-id]",
	Short: "Update an existing workflow",
	Args:  cobra.ExactArgs(1),
	RunE:  runWorkflowUpdate,
}

var workflowDeleteCmd = &cobra.Command{
	Use:   "delete [workflow-id]",
	Short: "Delete a workflow",
	Args:  cobra.ExactArgs(1),
	RunE:  runWorkflowDelete,
}

var workflowListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all workflows",
	RunE:  runWorkflowList,
}

var workflowGetCmd = &cobra.Command{
	Use:   "get [workflow-id]",
	Short: "Get workflow details",
	Args:  cobra.ExactArgs(1),
	RunE:  runWorkflowGet,
}

var workflowExecuteCmd = &cobra.Command{
	Use:   "execute [workflow-id]",
	Short: "Execute a workflow",
	Long: `Execute a workflow with optional input data.

Examples:
  # Execute with input from file
  catalyst workflow execute my-workflow -f input.json

  # Execute with inline input
  catalyst workflow execute my-workflow -d '{"phone": "+1234567890", "message": "Hello"}'

  # Execute and wait for completion
  catalyst workflow execute my-workflow --wait

  # Execute and stream logs
  catalyst workflow execute my-workflow --stream`,
	Args: cobra.ExactArgs(1),
	RunE: runWorkflowExecute,
}

var workflowValidateCmd = &cobra.Command{
	Use:   "validate [file]",
	Short: "Validate workflow definition",
	Args:  cobra.ExactArgs(1),
	RunE:  runWorkflowValidate,
}

func init() {
	// Create flags
	workflowCreateCmd.Flags().StringP("file", "f", "", "Workflow definition file (YAML/JSON)")
	workflowCreateCmd.Flags().Bool("interactive", false, "Interactive workflow builder")
	workflowCreateCmd.Flags().String("template", "", "Create from template")
	workflowCreateCmd.Flags().String("ai", "", "Generate workflow using AI from description")
	workflowCreateCmd.Flags().String("description", "", "Workflow description")
	workflowCreateCmd.Flags().StringSlice("tags", []string{}, "Workflow tags")

	// Update flags
	workflowUpdateCmd.Flags().StringP("file", "f", "", "Updated workflow definition file")
	workflowUpdateCmd.Flags().String("name", "", "Update workflow name")
	workflowUpdateCmd.Flags().String("description", "", "Update description")

	// List flags
	workflowListCmd.Flags().StringSlice("tags", []string{}, "Filter by tags")
	workflowListCmd.Flags().String("status", "", "Filter by status (active|inactive)")
	workflowListCmd.Flags().Int("limit", 50, "Maximum number of results")

	// Execute flags
	workflowExecuteCmd.Flags().StringP("file", "f", "", "Input data file")
	workflowExecuteCmd.Flags().StringP("data", "d", "", "Input data (JSON)")
	workflowExecuteCmd.Flags().Bool("wait", false, "Wait for execution to complete")
	workflowExecuteCmd.Flags().Bool("stream", false, "Stream execution logs")
	workflowExecuteCmd.Flags().Duration("timeout", 0, "Execution timeout")
}

func runWorkflowCreate(cmd *cobra.Command, args []string) error {
	return executeWorkflowCreate(cmd, args)
}

func runWorkflowUpdate(cmd *cobra.Command, args []string) error {
	return executeWorkflowUpdate(cmd, args)
}

func runWorkflowDelete(cmd *cobra.Command, args []string) error {
	return executeWorkflowDelete(cmd, args)
}

func runWorkflowList(cmd *cobra.Command, args []string) error {
	return executeWorkflowList(cmd, args)
}

func runWorkflowGet(cmd *cobra.Command, args []string) error {
	return executeWorkflowGet(cmd, args)
}

func runWorkflowExecute(cmd *cobra.Command, args []string) error {
	return executeWorkflowExecute(cmd, args)
}

func runWorkflowValidate(cmd *cobra.Command, args []string) error {
	return executeWorkflowValidate(cmd, args)
}
