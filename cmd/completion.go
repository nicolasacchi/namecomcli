package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

func newCompletionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "completion [bash|zsh|fish|powershell]",
		Short: "Generate shell completion scripts",
		Long: `Generate shell completion scripts for namectl.

To load completions:

Bash:
  $ source <(namectl completion bash)
  # To load completions for each session, execute once:
  # Linux:
  $ namectl completion bash > /etc/bash_completion.d/namectl
  # macOS:
  $ namectl completion bash > $(brew --prefix)/etc/bash_completion.d/namectl

Zsh:
  $ source <(namectl completion zsh)
  # To load completions for each session, execute once:
  $ namectl completion zsh > "${fpath[1]}/_namectl"

Fish:
  $ namectl completion fish | source
  # To load completions for each session, execute once:
  $ namectl completion fish > ~/.config/fish/completions/namectl.fish

PowerShell:
  PS> namectl completion powershell | Out-String | Invoke-Expression
  # To load completions for each session, execute once:
  PS> namectl completion powershell > namectl.ps1
  # and source this file from your PowerShell profile.
`,
		DisableFlagsInUseLine: true,
		ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
		Args:                  cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
		RunE: func(cmd *cobra.Command, args []string) error {
			switch args[0] {
			case "bash":
				return cmd.Root().GenBashCompletion(os.Stdout)
			case "zsh":
				return cmd.Root().GenZshCompletion(os.Stdout)
			case "fish":
				return cmd.Root().GenFishCompletion(os.Stdout, true)
			case "powershell":
				return cmd.Root().GenPowerShellCompletionWithDesc(os.Stdout)
			}
			return nil
		},
	}

	return cmd
}
