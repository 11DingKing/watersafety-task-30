package domain

func ResubmitRoutingRequired(status ItemStatus) bool {
	return status == StatusReturned
}
