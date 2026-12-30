// Spec of the root podman image (T1, T2, T11): the podman feature with
// rootless: false (the default is rootless).
image: managed: {
	shell: "bash"
	features: podman: rootless: false
}
