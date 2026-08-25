package domain

// ClosureCheckpoints builds the checkpoint view used by closing and status
// responses. It copies the input so caller-owned state is never changed.
func ClosureCheckpoints(items []Checkpoint) []Checkpoint {
	out := append([]Checkpoint(nil), items...)
	for index := range out {
		if out[index].Critical && out[index].Evidence != "" {
			out[index].State = Confirmed
		}
	}
	return out
}
