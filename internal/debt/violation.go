// Package debt holds a deliberate depguard violation, reverted in the next commit (TASK-12).
package debt

import "github.com/go-chi/chi/v5"

// Router breaks the dependency rule on purpose.
func Router() *chi.Mux { return chi.NewRouter() }
