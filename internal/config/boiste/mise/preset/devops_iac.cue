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

	// Ansible. https://docs.ansible.com
	ansible: #Preset & {
		#requires: [_python]
		outbounds: {"galaxy.ansible.com:443": true}
		#tools: "ansible-core": *"latest" | string
	}

	// Packer. https://developer.hashicorp.com/packer
	packer: #Preset & {
		buildOutbounds: {"releases.hashicorp.com:443": true}
		#tools: packer: *"latest" | string
	}
}
