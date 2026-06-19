package engine

// Engine is the core main loop of go-tiny-claw.
type Engine struct{}

func New() *Engine {
	return &Engine{}
}

func (e *Engine) Run() error {
	select {}
}
