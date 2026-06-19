package tools

// Registry manages tool registration and middleware.
type Registry struct{}

func New() *Registry {
	return &Registry{}
}

func (r *Registry) Register(name string, fn any) {
}
