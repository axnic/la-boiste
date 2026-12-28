package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"la-boiste/internal/config/scaffold"
	"la-boiste/internal/environment"
	"la-boiste/internal/render"
	"la-boiste/internal/sh"
)

// initOptions holds the flags of init.
type initOptions struct {
	agent, lang, preset, ade, ide []string
	provider                      []string
	name                          string
}

func newInitCmd(a *app) *cobra.Command {
	o := &initOptions{}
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

			return o.run(cmd, a.ui(), folder)
		},
	}
	cmd.Flags().StringSliceVar(&o.agent, "agent", []string{scaffold.DefaultAgent}, "`AGENT`s to install, with commas: names of the library")
	cmd.Flags().StringSliceVar(&o.lang, "lang", nil, "`LANGUAGE`s to install, with commas: names of the library")
	cmd.Flags().StringSliceVar(&o.provider, "git-provider", []string{scaffold.DefaultForge}, "Git `PROVIDER`s to open, with commas: names of the library, or "+scaffold.NoForge+" alone")
	cmd.Flags().StringSliceVar(&o.preset, "preset", nil, "`PRESET`s of tools, with commas")
	cmd.Flags().StringSliceVar(&o.ade, "ade", nil, "`ADE`s of this computer, with commas")
	cmd.Flags().StringSliceVar(&o.ide, "ide", nil, "`IDE`s, with commas")
	cmd.Flags().StringVar(&o.name, "name", "", "`NAME` of the sandbox (default: the name of the folder)")

	cmd.ValidArgsFunction = cobra.FixedCompletions(nil, cobra.ShellCompDirectiveFilterDirs)

	for flag, pkg := range initFlags {
		_ = cmd.RegisterFlagCompletionFunc(flag, completeProducts(pkg)) // fails only for an unknown flag
	}

	_ = cmd.RegisterFlagCompletionFunc("name", cobra.NoFileCompletions) // fails only for an unknown flag

	return cmd
}

// initFlags are the flags of init that take products, and their package.
var initFlags = map[string]string{"agent": "agentic", "lang": "lang", "git-provider": "scm", "preset": "preset", "ade": "ade", "ide": "ide"}

// productChoices are the values of a flag of init.
func productChoices(pkg string) ([]string, error) {
	if pkg == "scm" {
		return scaffold.ForgeNames()
	}

	c, err := scaffold.Category(pkg)

	return c.Names(), err
}

func completeProducts(pkg string) func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
	return func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
		names, err := productChoices(pkg)
		if err != nil {
			return nil, cobra.ShellCompDirectiveError
		}

		return names, cobra.ShellCompDirectiveNoFileComp
	}
}

// product is the product that a value of the flag names, or a usage error.
func (o *initOptions) product(cmd *cobra.Command, flag, v string) (scaffold.Product, error) {
	pkg := initFlags[flag]

	p, found, err := scaffold.FindProduct(pkg, v)
	if err != nil {
		return p, badUsage(fmt.Sprintf("invalid value '%s' for '--%s': %v", v, flag, err))
	}

	if found {
		return p, nil
	}

	names, err := productChoices(pkg)
	if err != nil {
		return p, err
	}

	e := usageErr(cmd.UseLine(), fmt.Sprintf("invalid value '%s' for '--%s'", v, flag), v, render.SimilarTip("value", v, names))
	e.Extra = "[possible values: " + strings.Join(names, ", ") + "]"

	return p, e
}

// options reads the flags.
func (o *initOptions) options(cmd *cobra.Command) (scaffold.Options, error) {
	opts := scaffold.Options{}

	for _, list := range []struct {
		flag   string
		values []string
		to     *[]scaffold.Product
	}{{"agent", o.agent, &opts.Agents}, {"lang", o.lang, &opts.Languages}, {"preset", o.preset, &opts.Extras}, {"ade", o.ade, &opts.Extras}, {"ide", o.ide, &opts.Extras}} {
		for _, v := range list.values {
			p, err := o.product(cmd, list.flag, v)
			if err != nil {
				return opts, err
			}

			*list.to = scaffold.AddProduct(*list.to, p)
		}
	}

	if len(opts.Agents) == 0 {
		return opts, badUsage("give one agent at least in '--agent'")
	}

	if slices.Contains(o.provider, scaffold.NoForge) {
		if len(o.provider) > 1 {
			return opts, badUsage("use '" + scaffold.NoForge + "' alone in '--git-provider'")
		}

		return opts, nil
	}

	for _, v := range o.provider {
		p, err := o.product(cmd, "git-provider", v)
		if err != nil {
			return opts, err
		}

		if !slices.Contains(opts.Forges, p.Name) {
			opts.Forges = append(opts.Forges, p.Name)
		}
	}

	return opts, nil
}

// run writes the file and says what it chose. It never replaces a file.
func (o *initOptions) run(cmd *cobra.Command, u *render.Terminal, folder string) error {
	ctx := cmd.Context()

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

	opts, err := o.options(cmd)
	if err != nil {
		return err
	}

	opts.Name = name
	opts.GitName, opts.GitEmail = gitConfig(ctx, "user.name"), gitConfig(ctx, "user.email")

	content, err := scaffold.File(opts)
	if err != nil {
		return err
	}

	// Two products can refuse each other: then no file is written.
	if _, err := environment.Preview(content); err != nil {
		return err
	}

	if err := writeNew(abs, content); err != nil {
		return err
	}

	agents := strings.Join(scaffold.ProductNames(opts.Agents), ", ")

	u.Info("Wrote " + filepath.Join(folder, "Boistefile.cue"))
	u.Info(fmt.Sprintf("  name          %s\n  agent         %s\n  git provider  %s", opts.Name, agents, cmp.Or(strings.Join(opts.Forges, ", "), scaffold.NoForge)))

	if len(opts.Languages) > 0 {
		u.Info("  language      " + strings.Join(scaffold.ProductNames(opts.Languages), ", "))
	}

	if len(opts.Extras) > 0 {
		u.Info("  also          " + strings.Join(scaffold.ProductNames(opts.Extras), ", "))
	}

	if opts.HasGit() {
		u.Info(fmt.Sprintf("  author        %s <%s>, from the git configuration of the Host", opts.GitName, opts.GitEmail))
	} else {
		u.Info("  author        none: git has no usable user.name and user.email. Set #mise.git in the file")
	}

	if h := opts.Hostless(); h != "" {
		u.Info("\nThe library opens no host for " + h + ": add the hosts of its service to allowOutbound.")
	}

	u.Info("\nNext:")

	if folder != "." {
		u.Info("  cd " + sh.Quote(folder))
	}

	u.Info("  la-boiste start   # shows the changes and asks before it starts\n  la-boiste ssh     # then run the agent: " + strings.Join(scaffold.ProductNames(opts.Agents), ", then "))

	return nil
}

// noBoistefile is an error when dir has a configuration file.
func noBoistefile(dir string) error {
	for _, n := range []string{"Boistefile", "Boistefile.cue"} {
		if _, err := os.Lstat(filepath.Join(dir, n)); err == nil {
			return cliError(fmt.Sprintf("%s exists in this folder already", n), n, "run 'la-boiste check' to check it, or give another folder: 'la-boiste init <FOLDER>'")
		}
	}

	return nil
}

// writeNew writes Boistefile.cue in dir, which it makes when it is missing.
func writeNew(dir string, content []byte) error {
	if err := noBoistefile(dir); err != nil {
		return err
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
