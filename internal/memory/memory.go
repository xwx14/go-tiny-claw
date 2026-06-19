package memory

// Store persists conversation state to the filesystem.
type Store struct {
	basePath string
}

func New(basePath string) *Store {
	return &Store{basePath: basePath}
}
