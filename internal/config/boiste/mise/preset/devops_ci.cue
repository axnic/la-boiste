// Category: Continuous integration.

package preset

devops: {
	// GitHub Actions: act and actionlint. https://nektosact.com,
	// https://github.com/rhysd/actionlint
	"github-actions": #Preset & {
		#tools: {
			act:        *"latest" | string
			actionlint: *"latest" | string
		}
	}
}
