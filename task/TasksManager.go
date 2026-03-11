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
	for i := range manager.Tasks {
		if manager.Tasks[i].Name == taskName {
			manager.Tasks[i].Completed = true
		}
	}
}
