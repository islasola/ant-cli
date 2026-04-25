package skillscmd

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/spf13/cobra"
)

var skillsPath string

func NewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "skills",
		Short: "Manage ant skills for Claude Code",
	}

	installCmd := &cobra.Command{
		Use:   "install",
		Short: "Install SKILL.md files for Claude Code",
		RunE:  runInstall,
	}
	installCmd.Flags().StringVar(&skillsPath, "path", defaultSkillsPath(), "Install path for skills")

	cmd.AddCommand(installCmd)
	return cmd
}

func defaultSkillsPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".claude", "skills")
}

func skillsSourceDir() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(filename), "..", "..", "skills")
}

func runInstall(cmd *cobra.Command, args []string) error {
	srcDir := skillsSourceDir()

	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return fmt.Errorf("reading skills from %s: %w", srcDir, err)
	}

	if err := os.MkdirAll(skillsPath, 0755); err != nil {
		return fmt.Errorf("creating skills directory: %w", err)
	}

	var installed []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		srcFile := filepath.Join(srcDir, entry.Name(), "SKILL.md")
		data, err := os.ReadFile(srcFile)
		if err != nil {
			continue
		}

		destDir := filepath.Join(skillsPath, entry.Name())
		if err := os.MkdirAll(destDir, 0755); err != nil {
			return fmt.Errorf("creating %s: %w", destDir, err)
		}

		destFile := filepath.Join(destDir, "SKILL.md")
		if err := os.WriteFile(destFile, data, 0644); err != nil {
			return fmt.Errorf("writing %s: %w", destFile, err)
		}

		installed = append(installed, entry.Name())
		fmt.Printf("Installed: %s\n", entry.Name())
	}

	fmt.Printf("\n%d skills installed to %s\n", len(installed), skillsPath)
	return nil
}
