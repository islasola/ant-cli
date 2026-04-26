package skillscmd

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/islasola/ant-cli/skills"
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

func runInstall(cmd *cobra.Command, args []string) error {
	if err := os.MkdirAll(skillsPath, 0755); err != nil {
		return fmt.Errorf("creating skills directory: %w", err)
	}

	var installed []string
	err := fs.WalkDir(skills.FS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Base(path) != "SKILL.md" {
			return nil
		}

		data, err := skills.FS.ReadFile(path)
		if err != nil {
			return fmt.Errorf("reading embedded %s: %w", path, err)
		}

		skillName := filepath.Dir(path)
		destDir := filepath.Join(skillsPath, skillName)
		if err := os.MkdirAll(destDir, 0755); err != nil {
			return fmt.Errorf("creating %s: %w", destDir, err)
		}

		destFile := filepath.Join(destDir, "SKILL.md")
		if err := os.WriteFile(destFile, data, 0644); err != nil {
			return fmt.Errorf("writing %s: %w", destFile, err)
		}

		installed = append(installed, skillName)
		fmt.Printf("Installed: %s\n", skillName)
		return nil
	})
	if err != nil {
		return err
	}

	fmt.Printf("\n%d skills installed to %s\n", len(installed), skillsPath)
	return nil
}
