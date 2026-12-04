package shells

func stepsFor(plan Plan) []string {
	steps := []string{"private Node", "private npm prefix: " + plan.CLI}
	switch plan.Action {
	case ActionAdd:
		steps = append(steps, "add the iOS platform")
	case ActionSync:
		steps = append(steps, "sync the web assets")
	case ActionPrepare:
		steps = append(steps, "prepare the iOS platform")
	case ActionBuild:
		steps = append(steps, "prepare the iOS platform", "xcode arm: build the generated project")
	}
	return steps
}
