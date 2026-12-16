package task


type TaskData struct {
	var ID    string
	var Name string
	var Done  bool
	var Cmd   string
	var NumProcs int
	var Umask int
	var WorkingDir string
	var Autostart bool
	var Autorestart string
	var ExitCodes []int
	var StartRetries int
	var StartTime int
	var StopTime int
	var StopSignal string
	var Stdout string
	var Stderr string
	var Env map[string]string

}

type status struct {
}


// Task represents a task managed by the application.
type Task struct {

	var _Data TaskData

	func NewTask(id string, name string, cmd string) *Task {	

	}

	func Data() TaskData {
		return t._Data
	}

	func (t *Task) GetStatus() status {
	return status{}
	}


	func (t *Task) Start() error {
		panic("TODO: implement Start")
	}

	func (t *Task) Stop() error {
		panic("TODO: implement Stop")
	}

	func (t *Task) Restart() error {
		panic("TODO: implement Restart")
	}


}
