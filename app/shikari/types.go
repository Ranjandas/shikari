package shikari

type ShikariCluster struct {
	Name         string
	Arch         string
	NumServers   uint8
	NumClients   uint8
	ServersSet   bool // whether the number of servers was given, used by scale
	ClientsSet   bool // whether the number of clients was given, used by scale
	Template     string
	EnvVars      []string
	ImgPath      string
	Force        bool // flag to whether force operations
	CPUs         int
	ServerCPUs   int
	ClientCPUs   int
	Memory       string
	ServerMemory string
	ClientMemory string
	Disk         string
	ServerDisk   string
	ClientDisk   string
	Network      string
	Ordered      bool   // spawn servers before clients on create
	Rollback     bool   // delete newly created VMs if create fails partway
	PreDestroy   string // remote command to run before deleting VMs on scale down
}
