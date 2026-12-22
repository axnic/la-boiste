// Package sshagent is an SSH agent that shows only the declared keys of a
// source agent, and the daemon service that serves it to the MicroVM.
//
// List returns the declared keys only. Sign with any other key is refused.
// Add, Remove, Lock and Unlock are refused: the VM cannot change the source.
package sshagent

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"

	"la-boiste/internal/runtime/sandbox"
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
func NewFilter(source string, allow []string) (*Filter, error) {
	f := &Filter{Source: source, allow: map[string]bool{}, log: slog.Default()}
	for _, a := range allow {
		k, _, _, _, err := ssh.ParseAuthorizedKey([]byte(a))
		if err != nil {
			return nil, fmt.Errorf("allowed key %q: %w", sandbox.Trunc(a, 40), err)
		}

		f.allow[string(k.Marshal())] = true
	}

	return f, nil
}

// Serve answers the agent protocol on one connection of the VM.
func (f *Filter) Serve(c net.Conn) error {
	defer func() { _ = c.Close() }() // ServeAgent returns when the VM closed it

	return agent.ServeAgent(f, c)
}

// source connects to the source agent. The caller calls done at the end of
// the operation. The agent interface carries no context, so the dial has none.
func (f *Filter) source() (a agent.ExtendedAgent, done func(), err error) {
	c, err := new(net.Dialer).DialContext(context.Background(), "unix", f.Source)
	if err != nil {
		return nil, nil, fmt.Errorf("source agent: %w", err)
	}

	return agent.NewClient(c), func() { _ = c.Close() }, nil
}

// List returns the keys of the source agent that are declared.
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

// Sign signs data with key, when key is declared.
func (f *Filter) Sign(key ssh.PublicKey, data []byte) (*ssh.Signature, error) {
	return f.SignWithFlags(key, data, 0)
}

// SignWithFlags signs data with key and flags, when key is declared.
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

// Add is refused: the VM cannot change the source agent.
func (f *Filter) Add(agent.AddedKey) error {
	f.log.Info("agent add refused")

	return ErrRefused
}

// Remove is refused: the VM cannot change the source agent.
func (f *Filter) Remove(ssh.PublicKey) error {
	f.log.Info("agent remove refused")

	return ErrRefused
}

// RemoveAll is refused: the VM cannot change the source agent.
func (f *Filter) RemoveAll() error {
	f.log.Info("agent remove-all refused")

	return ErrRefused
}

// Lock is refused: the VM cannot change the source agent.
func (f *Filter) Lock([]byte) error {
	f.log.Info("agent lock refused")

	return ErrRefused
}

// Unlock is refused: the VM cannot change the source agent.
func (f *Filter) Unlock([]byte) error {
	f.log.Info("agent unlock refused")

	return ErrRefused
}

// Signers is refused: a signer would expose every key of the source agent.
func (f *Filter) Signers() ([]ssh.Signer, error) { return nil, ErrRefused }

// Extension is not supported: an extension could reach the source agent
// around the filter.
func (f *Filter) Extension(string, []byte) ([]byte, error) { return nil, agent.ErrExtensionUnsupported }
