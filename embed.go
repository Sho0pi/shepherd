// Package shepherd holds the embedded prompt and banner assets.
// The embed directives must live next to the files (go:embed cannot
// reference parent directories), which is why this package sits at the
// repo root while all logic lives under internal/.
package shepherd

import _ "embed"

//go:embed SHEPHERD.md
var ShepherdMD string

//go:embed prompts/worker-brief.md
var WorkerBriefMD string

//go:embed prompts/reviewer.md
var ReviewerMD string

//go:embed assets/banner.txt
var Banner string
