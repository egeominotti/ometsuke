package ledger

// Container describes the container a process runs in.
type Container struct {
	ID          ContainerID
	Name, Image string
}

// Detail is an entry together with the context needed to explain it.
type Detail struct {
	Entry     Entry
	Process   Process
	Container Container
	Lineage   []Process
}
