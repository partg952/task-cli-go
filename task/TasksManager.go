package task

type Manager struct {
	Tasks []Task
}

func NewManager() *Manager {
	return &Manager{
		Tasks: []Task{},
	}
}

func (manager *Manager) Add(task Task) {
	manager.Tasks = append(manager.Tasks, task)
}
func (manager *Manager) SetComplete(taskName string) {
	for _, v := range manager.Tasks {
		if v.Name == taskName {
			v.Completed = true
		}
	}
}
