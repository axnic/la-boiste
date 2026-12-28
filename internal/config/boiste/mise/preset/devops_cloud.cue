// Category: Cloud providers.

package preset

devops: {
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
}
