package manager

import "github.com/tekibo/idev/internal/manager/build"

// BuildRoute is one detected project and its arm route.
type BuildRoute = build.Route

// BuildRouteFor detects the project kind and returns the route to its arm.
func (a *App) BuildRouteFor(project string) BuildRoute {
	return build.RouteFor(a.Config, project)
}
