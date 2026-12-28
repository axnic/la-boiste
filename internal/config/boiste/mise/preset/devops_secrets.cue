// Category: Secrets.

package preset

devops: {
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
}
