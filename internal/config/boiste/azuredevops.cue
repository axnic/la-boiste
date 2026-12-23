package boiste

// Azure DevOps Services: git over HTTPS, and git over SSH. No knownHosts: the
// keys come from a scan of its SSH server (trust on first use).
// https://learn.microsoft.com/en-us/azure/devops/organizations/security/allow-list-ip-url
azuredevops: outbounds: {"dev.azure.com:443": true, "ssh.dev.azure.com:22": true}
