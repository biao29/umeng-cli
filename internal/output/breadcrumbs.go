package output

// Breadcrumb suggests a follow-up command.
type Breadcrumb struct {
	Action string `json:"action"`
	Cmd    string `json:"cmd"`
	Desc   string `json:"desc"`
}
