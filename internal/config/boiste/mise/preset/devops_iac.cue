// Category: Infrastructure as code.

package preset

import "la-boiste.dev/boiste/mise/scm"

devops: {
	// Terraform (or OpenTofu) and Terragrunt. https://developer.hashicorp.com/terraform,
	// https://opentofu.org, https://terragrunt.gruntwork.io
	// The providers come from their registry and from GitHub: the hosts of the
	// GitHub forge, and the one that its release downloads redirect to.
	terraform: #Preset & {
		#free: _
		outbounds: {
			for h, _ in scm.github.outbounds {(h): true}
			"release-assets.githubusercontent.com:443": true
			if #free {"registry.opentofu.org:443": true}
			if !#free {
				"registry.terraform.io:443":  true
				"releases.hashicorp.com:443": true
			}
		}
		if !#free {buildOutbounds: {"releases.hashicorp.com:443": true}}
		#tools: {
			if #free {opentofu: *"latest" | string}
			if !#free {terraform: *"latest" | string}
			terragrunt: *"latest" | string
		}
	}

	// Pulumi. Its plugins come from get.pulumi.com or GitHub.
	// https://www.pulumi.com/docs/
	pulumi: #Preset & {
		outbounds: {"api.pulumi.com:443": true, "get.pulumi.com:443": true}
		#tools: pulumi: *"latest" | string
	}

	// Ansible, with ansible-lint, Molecule, yamllint and the Python modules
	// jmespath and passlib in the environment of ansible-core. Its SSH keeps
	// one connection for each host and uses pipelining.
	// https://docs.ansible.com, https://docs.ansible.com/projects/molecule
	ansible: #Preset & {
		#requires: [_python]
		outbounds: {"galaxy.ansible.com:443": true}
		#tools: {
			"pypi:ansible-core[uvx_args=--with jmespath --with passlib]": *"latest" | string
			"pypi:ansible-lint":                                          *"latest" | string
			"pypi:molecule":                                              *"latest" | string
		}
		#packages: yamllint: true

		// "/etc": an "ansible.cfg" of your project and your "~/.ssh/config"
		// win. The "ssh_config" that the CLI writes is on the Host: it is not
		// this file.
		#use: files: {
			"/etc/ansible/ansible.cfg": content: """
				[ssh_connection]
				pipelining = True
				ssh_args = -C -o ControlMaster=auto -o ControlPersist=10m

				"""
			"/etc/ssh/ssh_config.d/50-ansible.conf": content: """
				Host *
				    ControlMaster auto
				    ControlPersist 10m
				    ControlPath /tmp/ssh-%C

				"""
		}
	}
	// Packer. https://developer.hashicorp.com/packer
	packer: #Preset & {
		buildOutbounds: {"releases.hashicorp.com:443": true}
		#tools: packer: *"latest" | string
	}
}
