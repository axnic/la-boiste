// Category: Cloud providers.

package preset

devops: {
	// AWS CLI, SAM CLI, s5cmd, rclone and aws-vault.
	// https://docs.aws.amazon.com/cli/, https://github.com/peak/s5cmd
	aws: #Preset & {
		// Every AWS API, in every region. A wide rule: it also opens what
		// other AWS customers publish on "amazonaws.com".
		outbounds:      {"*.amazonaws.com:443": true}
		buildOutbounds: {"awscli.amazonaws.com:443": true}
		#tools: {
			"aws-cli":     *"latest" | string
			"aws-sam-cli": *"latest" | string
			s5cmd:         *"latest" | string
			rclone:        *"latest" | string
			"aws-vault":   *"latest" | string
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
}
