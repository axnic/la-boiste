// Category: Kubernetes.

package preset

devops: {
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

	// Local clusters. They bring the preset "docker", so they cannot go with
	// "podman".
	// https://kind.sigs.k8s.io, https://minikube.sigs.k8s.io
	kind: #Preset & {
		#requires: [kubernetes, container.docker]
		#tools: kind: *"latest" | string
	}

	minikube: #Preset & {
		#requires: [kubernetes, container.docker]
		#tools: minikube: *"latest" | string
	}
}
