// Package features says which framework features this application uses.
// Each feature is documented in go-framework (hover its name, or see the framework README).
package features

import "github.com/JDarwind/go-framework/feature"

// All only switches features on or off; their settings are in project.Config.
func All() feature.Flags {
	return feature.Flags{
		feature.WebAPI:   true,
		feature.Database: false,
		// Runs only when Database is on.
		feature.Migration: true,
	}
}
