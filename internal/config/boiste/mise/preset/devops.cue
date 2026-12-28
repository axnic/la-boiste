package preset

import "la-boiste.dev/boiste/mise/lang"

// The hosts of the run time that are yours (your clusters, your chart
// repositories, your servers, your cloud region) are not opened: add them to
// "allowOutbound". A preset opens only the fixed public service of its tool.
// The build hosts of a tool that is not on GitHub are in "buildOutbounds".

// Python and uv, for the tools that mise installs from PyPI (Ansible, Azure CLI)
// and the tools that need a Python (gcloud).
_python: #Preset & {
	buildOutbounds: lang.python.buildOutbounds & lang.python.outbounds
	#tools: {
		python: lang.python.#version
		uv:     *"latest" | string
	}
}

devops: {
	// Terraform (or OpenTofu) and Terragrunt. https://developer.hashicorp.com/terraform,
	// https://opentofu.org, https://terragrunt.gruntwork.io
	// Most providers of the OpenTofu registry come from GitHub at run time: open
	// it (for example with scm.github.#use).
	terraform: #Preset & {
		#free: _
		outbounds: {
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

	// Kubernetes. https://kubernetes.io/docs/reference/kubectl/,
	// https://kustomize.io, https://helm.sh/docs/, https://k9scli.io
	kubernetes: #Preset & {
		buildOutbounds: {"dl.k8s.io:443": true, "get.helm.sh:443": true}
		#tools: {
			kubectl:   *"latest" | string
			kustomize: *"latest" | string
			helm:      *"latest" | string
			k9s:       *"latest" | string
		}
	}

	// Argo CD CLI. https://argo-cd.readthedocs.io
	argocd: #Preset & {
		#requires: [kubernetes]
		#tools: argocd: *"latest" | string
	}

	// Flux CLI. https://fluxcd.io/flux/cmd/
	flux: #Preset & {
		#requires: [kubernetes]
		#tools: flux2: *"latest" | string
	}

	// Docker CLI, Compose ("docker-compose") and lazydocker, without an engine
	// ("#mise: containerEngine" installs one). https://docs.docker.com
	docker: #Preset & {
		buildOutbounds: {"download.docker.com:443": true}
		#tools: {
			"docker-cli":     *"latest" | string
			"docker-compose": *"latest" | string
			lazydocker:       *"latest" | string
		}
	}

	// Ansible. https://docs.ansible.com
	ansible: #Preset & {
		#requires: [_python]
		outbounds: {"galaxy.ansible.com:443": true}
		#tools: "ansible-core": *"latest" | string
	}

	// AWS CLI and SAM CLI. https://docs.aws.amazon.com/cli/
	aws: #Preset & {
		buildOutbounds: {"awscli.amazonaws.com:443": true}
		#tools: {
			"aws-cli":     *"latest" | string
			"aws-sam-cli": *"latest" | string
		}
	}

	// Google Cloud CLI. https://cloud.google.com/sdk/docs
	gcp: #Preset & {
		#requires:      [_python]
		outbounds:      {"accounts.google.com:443": true, "oauth2.googleapis.com:443": true}
		buildOutbounds: {"storage.googleapis.com:443": true, "dl.google.com:443": true}
		#tools: gcloud: *"latest" | string
	}

	// Azure CLI. https://learn.microsoft.com/cli/azure/
	azure: #Preset & {
		#requires: [_python]
		outbounds: {"login.microsoftonline.com:443": true, "management.azure.com:443": true}
		#tools: "azure-cli": *"latest" | string
	}

	// Pulumi. Its plugins come from get.pulumi.com or GitHub.
	// https://www.pulumi.com/docs/
	pulumi: #Preset & {
		outbounds: {"api.pulumi.com:443": true, "get.pulumi.com:443": true}
		#tools: pulumi: *"latest" | string
	}

	// Vault (or OpenBao) CLI. https://developer.hashicorp.com/vault,
	// https://openbao.org
	vault: #Preset & {
		#free: _
		if !#free {buildOutbounds: {"releases.hashicorp.com:443": true}}
		#tools: {
			if #free {openbao: *"latest" | string}
			if !#free {vault: *"latest" | string}
		}
	}

	// Packer. https://developer.hashicorp.com/packer
	packer: #Preset & {
		buildOutbounds: {"releases.hashicorp.com:443": true}
		#tools: packer: *"latest" | string
	}

	// Local clusters. They need a container engine ("#mise: containerEngine").
	// https://kind.sigs.k8s.io, https://minikube.sigs.k8s.io
	kind: #Preset & {
		#requires: [kubernetes]
		#tools: kind: *"latest" | string
	}
	minikube: #Preset & {
		#requires: [kubernetes]
		#tools: minikube: *"latest" | string
	}

	// GitHub Actions: act and actionlint. https://nektosact.com,
	// https://github.com/rhysd/actionlint
	"github-actions": #Preset & {
		#tools: {
			act:        *"latest" | string
			actionlint: *"latest" | string
		}
	}
}
