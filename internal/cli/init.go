package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"la-boiste/internal/config/scaffold"
	"la-boiste/internal/render"
	"la-boiste/internal/sh"
)

// initOptions holds the flags of init.
type initOptions struct {
	agent, forge choice
	name         string
}

func newInitCmd(a *app) *cobra.Command {
	o := &initOptions{
		agent: choice{name: "agent", meta: "AGENT", v: scaffold.Agents[0], allowed: scaffold.Agents},
		forge: choice{name: "forge", meta: "FORGE", v: scaffold.Forges[0], allowed: scaffold.Forges},
	}
	cmd := &cobra.Command{
		Use:     "init [FOLDER] [OPTIONS]",
		GroupID: "begin",
		Short:   "Write a first Boistefile.cue",
		Args:    maxArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if a.file != "" {
				return badUsage("init writes Boistefile.cue in a folder: give the folder, not --config")
			}

			folder := "."
			if len(args) > 0 {
				folder = args[0]
			}

			return o.run(cmd.Context(), a.ui(), folder)
		},
	}
	cmd.Flags().Var(&o.agent, "agent", "Agent CLI to install: "+strings.Join(scaffold.Agents, ", "))
	cmd.Flags().Var(&o.forge, "forge", "Git forge to open: "+strings.Join(scaffold.Forges, ", "))
	cmd.Flags().StringVar(&o.name, "name", "", "`NAME` of the environment (default: the name of the folder)")

	cmd.ValidArgsFunction = cobra.FixedCompletions(nil, cobra.ShellCompDirectiveFilterDirs)
	// The only error is a flag that does not exist: TestInitCompletion sees it.
	_ = cmd.RegisterFlagCompletionFunc("agent", cobra.FixedCompletions(scaffold.Agents, cobra.ShellCompDirectiveNoFileComp))
	_ = cmd.RegisterFlagCompletionFunc("forge", cobra.FixedCompletions(scaffold.Forges, cobra.ShellCompDirectiveNoFileComp))
	_ = cmd.RegisterFlagCompletionFunc("name", cobra.NoFileCompletions)

	return cmd
}

// run writes the file and says what it chose. It never replaces a file.
func (o *initOptions) run(ctx context.Context, u *render.Terminal, folder string) error {
	abs, err := filepath.Abs(folder)
	if err != nil {
		return fmt.Errorf("find %s: %w", folder, err)
	}

	name := scaffold.Name(filepath.Base(abs))
	if o.name != "" {
		if name = o.name; name != scaffold.Name(name) {
			return badUsage(fmt.Sprintf("the name '%s' is not valid: use a-z, 0-9 and -, for example '%s'", name, scaffold.Name(name)))
		}
	}

	opts := scaffold.Options{
		Name: name, Agent: o.agent.v, Forge: o.forge.v,
		GitName: gitConfig(ctx, "user.name"), GitEmail: gitConfig(ctx, "user.email"),
	}

	content, err := scaffold.File(opts)
	if err != nil {
		return err
	}

	if err := writeNew(abs, content); err != nil {
		return err
	}

	u.Info("Wrote " + filepath.Join(folder, "Boistefile.cue"))
	u.Info(fmt.Sprintf("  name   %s\n  agent  %s\n  forge  %s", opts.Name, opts.Agent, opts.Forge))

	if opts.HasGit() {
		u.Info(fmt.Sprintf("  git    %s <%s>, from the git configuration of the Host", opts.GitName, opts.GitEmail))
	} else {
		u.Info("  git    no author: git has no usable user.name and user.email. Set #mise.git in the file")
	}

	u.Info("\nNext:")

	if folder != "." {
		u.Info("  cd " + sh.Quote(folder))
	}

	u.Info("  la-boiste start   # shows the changes and asks before it starts\n  la-boiste ssh     # then run the agent: " + opts.Agent)

	return nil
}

// writeNew writes Boistefile.cue in dir, which it makes when it is missing.
func writeNew(dir string, content []byte) error {
	for _, n := range []string{"Boistefile", "Boistefile.cue"} {
		if _, err := os.Lstat(filepath.Join(dir, n)); err == nil {
			return cliError(fmt.Sprintf("%s exists in this folder already", n), n, "run 'la-boiste check' to check it, or give another folder: 'la-boiste init <FOLDER>'")
		}
	}

	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // a folder of the user, like mkdir
		return fmt.Errorf("make the folder: %w", err)
	}

	// O_EXCL: never replace a file that appeared since the check.
	f, err := os.OpenFile(filepath.Join(dir, "Boistefile.cue"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644) //nolint:gosec // the folder is the choice of the user
	if err != nil {
		return fmt.Errorf("write the Boistefile: %w", err)
	}

	_, err = f.Write(content)

	return errors.Join(err, f.Close())
}

// gitConfig reads a key of the git configuration of the Host. It is "" when
// git or the key is missing.
func gitConfig(ctx context.Context, key string) string {
	out, err := exec.CommandContext(ctx, "git", "config", "--get", key).Output()
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(out))
}
