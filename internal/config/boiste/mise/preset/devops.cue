package preset

// The hosts of the run time are yours (your clusters, your chart repositories,
// your Argo CD server): these presets open none.
devops: {
	// Kubernetes. https://kubernetes.io/docs/reference/kubectl/,
	// https://kustomize.io, https://helm.sh/docs/
	kubernetes: #Preset & {
		// Hosts of the build: mise gets kubectl from dl.k8s.io and helm from
		// get.helm.sh. kustomize comes from GitHub. A closed build with these
		// hosts is not known (not tested on a MicroVM).
		buildOutbounds: {"dl.k8s.io:443": true, "get.helm.sh:443": true}

		#tools: {
			kubectl:   *"latest" | string
			kustomize: *"latest" | string
			helm:      *"latest" | string
		}
	}

	// Argo CD CLI, from GitHub. https://argo-cd.readthedocs.io
	argocd: #Preset & {
		#requires: [kubernetes]
		#tools: argocd: *"latest" | string
	}
}
