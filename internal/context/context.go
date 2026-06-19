package context

// Manager handles token monitoring and prompt assembly.
type Manager struct{}

func New() *Manager {
	return &Manager{}
}
