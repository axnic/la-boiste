// Package sshagent is an SSH agent that shows only the declared keys of a
// source agent. It is the only new security code of experiment 04.
//
// List returns the declared keys only. Sign with any other key is refused.
// Add, Remove, Lock and Unlock are refused: the VM cannot change the source.
package sshagent

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strings"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

// ErrRefused is the answer to every operation the filter does not permit.
var ErrRefused = errors.New("sshagent: refused")

// Filter connects to the source agent for each operation, so a restarted
// source agent is picked up.
type Filter struct {
	Source string          // Unix socket of the source agent
	allow  map[string]bool // marshaled public keys
	log    *slog.Logger
}

// NewFilter returns a filter. allow holds public keys in authorized_keys format.
// A nil log means slog.Default().
func NewFilter(source string, allow []string, log *slog.Logger) (*Filter, error) {
	f := &Filter{Source: source, allow: map[string]bool{}, log: log}
	for _, a := range allow {
		k, _, _, _, err := ssh.ParseAuthorizedKey([]byte(a))
		if err != nil {
			return nil, fmt.Errorf("allowed key %q: %w", trunc(a), err)
		}
		f.allow[string(k.Marshal())] = true
	}
	if f.log == nil {
		f.log = slog.Default()
	}
	return f, nil
}

// Serve answers the agent protocol on one connection of the VM.
func (f *Filter) Serve(c net.Conn) error {
	defer c.Close()
	return agent.ServeAgent(f, c)
}

func (f *Filter) source() (agent.ExtendedAgent, func(), error) {
	c, err := net.Dial("unix", f.Source)
	if err != nil {
		return nil, nil, fmt.Errorf("source agent: %w", err)
	}
	return agent.NewClient(c), func() { c.Close() }, nil
}

func (f *Filter) List() ([]*agent.Key, error) {
	a, done, err := f.source()
	if err != nil {
		return nil, err
	}
	defer done()
	all, err := a.List()
	if err != nil {
		return nil, err
	}
	var out []*agent.Key
	for _, k := range all {
		if f.allow[string(k.Marshal())] {
			out = append(out, k)
		}
	}
	f.log.Info("agent list", "shown", len(out), "total", len(all))
	return out, nil
}

func (f *Filter) Sign(key ssh.PublicKey, data []byte) (*ssh.Signature, error) {
	return f.SignWithFlags(key, data, 0)
}

func (f *Filter) SignWithFlags(key ssh.PublicKey, data []byte, flags agent.SignatureFlags) (*ssh.Signature, error) {
	if !f.allow[string(key.Marshal())] {
		f.log.Info("agent sign refused: key not declared", "key", ssh.FingerprintSHA256(key))
		return nil, ErrRefused
	}
	a, done, err := f.source()
	if err != nil {
		return nil, err
	}
	defer done()
	f.log.Info("agent sign", "key", ssh.FingerprintSHA256(key))
	return a.SignWithFlags(key, data, flags)
}

func (f *Filter) Add(agent.AddedKey) error                 { f.log.Info("agent add refused"); return ErrRefused }
func (f *Filter) Remove(ssh.PublicKey) error               { f.log.Info("agent remove refused"); return ErrRefused }
func (f *Filter) RemoveAll() error                         { f.log.Info("agent remove-all refused"); return ErrRefused }
func (f *Filter) Lock([]byte) error                        { f.log.Info("agent lock refused"); return ErrRefused }
func (f *Filter) Unlock([]byte) error                      { f.log.Info("agent unlock refused"); return ErrRefused }
func (f *Filter) Signers() ([]ssh.Signer, error)           { return nil, ErrRefused }
func (f *Filter) Extension(string, []byte) ([]byte, error) { return nil, agent.ErrExtensionUnsupported }

func trunc(s string) string {
	if len(s) > 40 {
		return s[:40] + "..."
	}
	return strings.TrimSpace(s)
}
