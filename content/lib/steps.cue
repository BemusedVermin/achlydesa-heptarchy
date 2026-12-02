package lib

import "github.com/bemusedvermin/achlydesa-heptarchy/internal/content"

// steps are the library's effect steps whose behavior is a rule in a module beside this file. A
// content set takes them as its own.
steps: [string]: content.#StepDef
steps: {
	// Takes amount from each selected part's integrity, never below 0, and severs a part it wears
	// out. amount is worked out for each part, with the part as the target part.
	// Begins an export when the day has reached the next export day, and schedules the one after:
	// export.star.
	export_if_due: {rule: "export.export_if_due", params: {}}
	damage: {rule: "body.damage", params: {parts: "channels", amount: "int_each"}}
}
